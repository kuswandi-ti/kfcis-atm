//go:build integration

package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/database"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

// This opt-in test exercises OTP issue, rotation and concurrent verification
// for a prepared synthetic Development member. It removes only test rows and retains audit.
func TestActivationOTPConcurrentVerificationSQLServer(t *testing.T) {
	if os.Getenv("AUTH_SQL_INTEGRATION") != "1" {
		t.Skip("explicit synthetic integration opt-in required")
	}
	t.Chdir("../..")
	startup, err := config.LoadStartup()
	if err != nil || startup.Environment != "development" || startup.Database.Name != "Koperasi" {
		t.Fatal("expected Development Koperasi configuration")
	}
	nik := os.Getenv("TEST_NIK")
	if nik == "" {
		t.Skip("synthetic member TEST_NIK is required")
	}
	db, err := database.OpenSQLServer(startup.Database)
	if err != nil {
		t.Fatal("Development database setup failed")
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error("Development database close failed")
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	var memberStatus int16
	var accountExists, emailPresent, notActivated, openActivations, duplicateEmails int
	err = db.QueryRowContext(ctx, `
SELECT m.Status,
       CASE WHEN a.NIK IS NULL THEN 0 ELSE 1 END,
       CASE WHEN COALESCE(a.Email, '') = '' THEN 0 ELSE 1 END,
       CASE WHEN a.ActivationDate IS NULL THEN 1 ELSE 0 END,
       (SELECT COUNT(*) FROM dbo.tbl_account_activation p
        WHERE p.NIK = m.NIK AND p.Status IN ('Ready','InProgress')),
       (SELECT COUNT(*) FROM dbo.tbl_account duplicate
        WHERE duplicate.Email = a.Email AND duplicate.NIK <> m.NIK)
FROM dbo.dbAnggota m
LEFT JOIN dbo.tbl_account a ON a.NIK = m.NIK
WHERE m.NIK = @p1;`, nik).Scan(&memberStatus, &accountExists, &emailPresent, &notActivated, &openActivations, &duplicateEmails)
	if err != nil {
		t.Fatal("synthetic activation fixture precondition query failed")
	}
	if memberStatus != 1 || openActivations != 0 || duplicateEmails != 0 || (accountExists == 1 && (emailPresent != 1 || notActivated != 1)) {
		t.Skipf("synthetic fixture preconditions not met (active=%t account=%t email=%t unactivated=%t openActivation=%t duplicateEmail=%t)", memberStatus == 1, accountExists == 1, emailPresent == 1, notActivated == 1, openActivations > 0, duplicateEmails > 0)
	}
	if accountExists == 0 {
		if _, err := db.ExecContext(ctx, `INSERT INTO dbo.tbl_account (NIK,Email) VALUES (@p1,@p2)`, nik, uuid.NewString()+"@example.invalid"); err != nil {
			t.Fatal("synthetic account fixture setup failed")
		}
		t.Cleanup(func() {
			cleanupCtx, stop := context.WithTimeout(context.Background(), 15*time.Second)
			defer stop()
			if _, err := db.ExecContext(cleanupCtx, `DELETE FROM dbo.tbl_account WHERE NIK=@p1`, nik); err != nil {
				t.Error("synthetic account fixture cleanup failed")
			}
		})
	}

	activationID := uuid.NewString()
	credentialHash := sha256.Sum256([]byte(uuid.NewString()))
	issuedAt := time.Now().UTC()
	if _, err := db.ExecContext(ctx, `
INSERT INTO dbo.tbl_account_activation
    (ActivationID,NIK,Status,ActivationCredentialHash,CredentialExpiresAt,CreatedAt)
VALUES (@p1,@p2,'Ready',@p3,@p4,@p5);`, activationID, nik, credentialHash[:], issuedAt.Add(5*time.Minute), issuedAt); err != nil {
		t.Fatal("synthetic activation fixture setup failed")
	}
	t.Cleanup(func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if _, err := db.ExecContext(cleanupCtx, `DELETE FROM dbo.tbl_account_otp WHERE ActivationID=@p1`, activationID); err != nil {
			t.Error("synthetic OTP cleanup failed")
		}
		if _, err := db.ExecContext(cleanupCtx, `DELETE FROM dbo.tbl_account_activation WHERE ActivationID=@p1`, activationID); err != nil {
			t.Error("synthetic activation cleanup failed")
		}
	})

	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		t.Fatal("synthetic OTP key generation failed")
	}
	hasher, err := security.NewActivationOTPHasher(1, map[uint16][]byte{1: key[:]})
	if err != nil {
		t.Fatal("synthetic OTP verifier setup failed")
	}
	const otp = "001234"
	digest, version, err := hasher.Digest(activationID, otp)
	if err != nil {
		t.Fatal("synthetic OTP digest setup failed")
	}
	repo, err := NewActivationRepository(db)
	if err != nil {
		t.Fatal("OTP repository setup failed")
	}
	issue := func(credential [sha256.Size]byte, at time.Time) string {
		id := uuid.NewString()
		if err := repo.IssueOTP(ctx, activationID, credential, at, func(state domain.ActivationIssueState) (domain.ActivationIssue, error) {
			if state.Email == "" || state.DuplicateEmail || (state.Status != "Ready" && state.Status != "InProgress") {
				t.Fatal("synthetic account activation preconditions changed")
			}
			return domain.ActivationIssue{ID: id, Hash: digest, KeyVersion: version, SentAt: at}, nil
		}); err != nil {
			t.Fatal("synthetic OTP issue transaction failed")
		}
		return id
	}
	firstOTP := issue(credentialHash, issuedAt)

	rotatedAt := issuedAt.Add(2 * time.Second)
	rotatedCredential := sha256.Sum256([]byte(uuid.NewString()))
	rotatedID, err := repo.StartOrRotate(ctx, nik, activationID, rotatedCredential, rotatedAt, rotatedAt.Add(5*time.Minute), func(string, uint16) (bool, error) {
		return true, nil
	})
	if err != nil || rotatedID != activationID {
		t.Fatal("synthetic activation credential rotation failed")
	}
	var invalidatedCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account_otp WHERE OTPID=@p1 AND Status='Invalidated'`, firstOTP).Scan(&invalidatedCount); err != nil || invalidatedCount != 1 {
		t.Fatal("credential rotation did not invalidate the prior active OTP")
	}
	oldVerified, err := repo.VerifyOTP(ctx, activationID, credentialHash, rotatedAt.Add(time.Second), func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error) {
		t.Fatal("old activation credential reached OTP verification")
		return domain.ActivationOTPDecision{}, nil
	})
	if err != nil || oldVerified {
		t.Fatal("old activation credential remained valid after rotation")
	}

	secondIssuedAt := rotatedAt.Add(2 * time.Second)
	secondOTP := issue(rotatedCredential, secondIssuedAt)
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			verified, err := repo.VerifyOTP(ctx, activationID, rotatedCredential, secondIssuedAt.Add(time.Second), func(state domain.ActivationOTPState) (domain.ActivationOTPDecision, error) {
				match, err := hasher.Verify(state.KeyVersion, activationID, otp, state.Hash)
				if err != nil || !match {
					return domain.ActivationOTPDecision{}, err
				}
				verifiedAt := time.Now().UTC()
				return domain.ActivationOTPDecision{Status: "Verified", FailedAttempts: state.FailedAttempts, VerifiedAt: &verifiedAt, TerminalAt: &verifiedAt}, nil
			})
			if err == nil && verified {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := accepted.Load(); got != 1 {
		t.Fatalf("SQL Server accepted the same OTP %d times; want exactly once", got)
	}
	var verifiedCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account_otp WHERE OTPID=@p1 AND Status='Verified'`, secondOTP).Scan(&verifiedCount); err != nil || verifiedCount != 1 {
		t.Fatal("verified OTP terminal state was not persisted")
	}

	finalRotationAt := time.Now().UTC()
	finalCredential := sha256.Sum256([]byte(uuid.NewString()))
	if _, err := repo.StartOrRotate(ctx, nik, activationID, finalCredential, finalRotationAt, finalRotationAt.Add(5*time.Minute), func(string, uint16) (bool, error) {
		return true, nil
	}); err != nil {
		t.Fatal("rotation after OTP verification failed")
	}
	var clearedProofCount int
	if err := db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM dbo.tbl_account_activation a
JOIN dbo.tbl_account_otp o ON o.ActivationID=a.ActivationID
WHERE a.ActivationID=@p1 AND a.VerifiedEmail IS NULL AND a.EmailVerifiedAt IS NULL
  AND o.OTPID=@p2 AND o.Status='Verified';`, activationID, secondOTP).Scan(&clearedProofCount); err != nil || clearedProofCount != 1 {
		t.Fatal("credential rotation did not clear the previously verified email proof")
	}
	oldVerified, err = repo.VerifyOTP(ctx, activationID, rotatedCredential, finalRotationAt.Add(time.Second), func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error) {
		t.Fatal("old verified OTP reached verification after credential rotation")
		return domain.ActivationOTPDecision{}, nil
	})
	if err != nil || oldVerified {
		t.Fatal("old verified OTP remained usable after credential rotation")
	}
}
