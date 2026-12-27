//go:build integration

package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/database"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

// This opt-in test temporarily prepares the dedicated synthetic account and
// restores its original account state. It only mutates internal auth tables.
func TestPasswordManagementSQLServer(t *testing.T) {
	if os.Getenv("AUTH_SQL_INTEGRATION") != "1" {
		t.Skip("explicit synthetic integration opt-in required")
	}
	t.Chdir("../..")
	startup, err := config.LoadStartup()
	if err != nil || startup.Environment != "development" || startup.Database.Name != "Koperasi" || !strings.HasPrefix(strings.ToUpper(startup.Database.Host), "VIVOBOOK-X515EA") {
		t.Fatal("expected approved Development Koperasi database")
	}
	nik := testSetting("TEST_NIK")
	if nik == "" {
		t.Fatal("dedicated synthetic TEST_NIK is required")
	}
	pepper, err := config.LoadPasswordPepperConfig()
	if err != nil {
		t.Fatal("password pepper configuration is unavailable")
	}
	hasher, err := security.NewPasswordHasher(pepper.ActiveVersion, pepper.Keys)
	if err != nil {
		t.Fatal("password hasher setup failed")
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
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var status int16
	var email string
	var oldHash sql.NullString
	var oldVersion sql.NullInt16
	var oldEmailVerified, oldActivation, oldUpdated sql.NullString
	err = db.QueryRowContext(ctx, `SELECT m.Status,a.Email,a.PasswordHash,a.PasswordPepperVersion,
CONVERT(varchar(33),a.EmailVerifiedAt,126),CONVERT(varchar(33),a.ActivationDate,126),CONVERT(varchar(33),a.UpdatedAt,126)
FROM dbo.dbAnggota m JOIN dbo.tbl_account a ON a.NIK=m.NIK WHERE m.NIK=@p1`, nik).
		Scan(&status, &email, &oldHash, &oldVersion, &oldEmailVerified, &oldActivation, &oldUpdated)
	if err != nil || status != 1 || email == "" {
		t.Fatal("dedicated synthetic account is not available and active")
	}
	var activeSessions, openResetRequests int
	if err = db.QueryRowContext(ctx, `SELECT
(SELECT COUNT(*) FROM dbo.tbl_account_session WHERE NIK=@p1 AND RevokedAt IS NULL AND RefreshExpiresAt>SYSUTCDATETIME()),
(SELECT COUNT(*) FROM dbo.tbl_account_password_reset WHERE NIK=@p1 AND Status='Issued' AND ExpiresAt>SYSUTCDATETIME())`, nik).
		Scan(&activeSessions, &openResetRequests); err != nil {
		t.Fatal("synthetic account precondition query failed")
	}
	if activeSessions != 0 || openResetRequests != 0 {
		t.Fatalf("synthetic account must have no active sessions or reset links (sessions=%d, links=%d)", activeSessions, openResetRequests)
	}
	emailDigest := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	var recentEmailRequests int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account_password_reset WHERE EmailHash=@p1 AND WindowStartedAt=(SELECT TOP (1) WindowStartedAt FROM dbo.tbl_account_password_reset WHERE EmailHash=@p1 ORDER BY WindowStartedAt DESC) AND WindowStartedAt>DATEADD(hour,-1,SYSUTCDATETIME())`, emailDigest[:]).Scan(&recentEmailRequests); err != nil {
		t.Fatal("synthetic reset quota precondition query failed")
	}
	if recentEmailRequests > 1 {
		t.Skip("synthetic account reset quota already has insufficient test capacity")
	}
	initialPassword := []byte("synthetic-integration-before")
	initialHash, initialVersion, err := hasher.Hash(initialPassword)
	clear(initialPassword)
	if err != nil {
		t.Fatal("synthetic password setup failed")
	}
	if _, err = db.ExecContext(ctx, `UPDATE dbo.tbl_account SET PasswordHash=@p1,PasswordPepperVersion=@p2,EmailVerifiedAt=SYSUTCDATETIME(),ActivationDate=SYSUTCDATETIME(),UpdatedAt=SYSUTCDATETIME() WHERE NIK=@p3`, initialHash, int16(initialVersion), nik); err != nil {
		t.Fatal("temporary synthetic account preparation failed")
	}
	requestIDs := []string{}
	testDevices := []string{}
	testSessions := []string{}
	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(func() {
		defer cleanupCancel()
		for _, id := range requestIDs {
			if _, e := db.ExecContext(cleanupCtx, `DELETE FROM dbo.tbl_account_password_reset WHERE ResetRequestID=@p1 AND NIK=@p2`, id, nik); e != nil {
				t.Error("synthetic reset cleanup failed")
			}
		}
		for i, id := range testSessions {
			if _, e := db.ExecContext(cleanupCtx, `DELETE FROM dbo.tbl_account_refresh_token WHERE SessionID=@p1 AND NIK=@p2`, id, nik); e != nil {
				t.Error("synthetic refresh token cleanup failed")
			}
			if _, e := db.ExecContext(cleanupCtx, `DELETE FROM dbo.tbl_account_session WHERE SessionID=@p1 AND NIK=@p2`, id, nik); e != nil {
				t.Error("synthetic session cleanup failed")
			}
			if i < len(testDevices) {
				if _, e := db.ExecContext(cleanupCtx, `DELETE FROM dbo.tbl_account_device WHERE DeviceID=@p1 AND NIK=@p2`, testDevices[i], nik); e != nil {
					t.Error("synthetic device cleanup failed")
				}
			}
		}
		var hashValue, versionValue, verifiedValue, activationValue, updatedValue any
		if oldHash.Valid {
			hashValue = oldHash.String
		}
		if oldVersion.Valid {
			versionValue = oldVersion.Int16
		}
		if oldEmailVerified.Valid {
			verifiedValue = oldEmailVerified.String
		}
		if oldActivation.Valid {
			activationValue = oldActivation.String
		}
		if oldUpdated.Valid {
			updatedValue = oldUpdated.String
		}
		if _, e := db.ExecContext(cleanupCtx, `UPDATE dbo.tbl_account SET PasswordHash=@p1,PasswordPepperVersion=@p2,EmailVerifiedAt=TRY_CONVERT(datetime2(7),@p3,126),ActivationDate=TRY_CONVERT(datetime2(7),@p4,126),UpdatedAt=TRY_CONVERT(datetime2(7),@p5,126) WHERE NIK=@p6`, hashValue, versionValue, verifiedValue, activationValue, updatedValue, nik); e != nil {
			t.Error("original synthetic account state restore failed")
		}
	})

	repo, err := NewPasswordManagementRepository(db)
	if err != nil {
		t.Fatal("password repository setup failed")
	}
	now := time.Now().UTC()
	current := []byte("synthetic-integration-before")
	changed := []byte("synthetic-integration-after-change")
	resetPassword := []byte("synthetic-integration-after-reset")
	defer clear(current)
	defer clear(changed)
	defer clear(resetPassword)

	firstID, secondID := uuid.NewString(), uuid.NewString()
	requestIDs = append(requestIDs, firstID, secondID)
	firstDigest, secondDigest := sha256.Sum256([]byte(uuid.NewString())), sha256.Sum256([]byte(uuid.NewString()))
	if _, err = repo.IssuePasswordReset(ctx, email, firstID, firstDigest, now); err != nil {
		t.Fatal("first synthetic reset request failed")
	}
	if _, err = repo.IssuePasswordReset(ctx, email, secondID, secondDigest, now.Add(time.Second)); err != nil {
		t.Fatal("second synthetic reset request failed")
	}
	if err = repo.ValidatePasswordReset(ctx, firstDigest, now.Add(2*time.Second)); !errors.Is(err, domain.ErrPasswordResetTokenInvalid) {
		t.Fatal("superseded reset token remained valid")
	}
	if err = repo.ValidatePasswordReset(ctx, secondDigest, now.Add(2*time.Second)); err != nil {
		t.Fatal("latest reset token was not valid")
	}
	if err = repo.RecordPasswordResetDelivery(ctx, secondID, true); err != nil {
		t.Fatal("reset delivery audit update failed")
	}

	changeSessionID, changeDeviceID := uuid.NewString(), uuid.NewString()
	changeAccessDigest := sha256.Sum256([]byte(uuid.NewString()))
	changeRefreshDigest := sha256.Sum256([]byte(uuid.NewString()))
	testDevices = append(testDevices, changeDeviceID)
	testSessions = append(testSessions, changeSessionID)
	if err = insertPasswordTestSession(ctx, db, nik, changeDeviceID, changeSessionID, changeAccessDigest, changeRefreshDigest, now); err != nil {
		t.Fatal("change-password session fixture failed")
	}
	otherSessionID, otherDeviceID := uuid.NewString(), uuid.NewString()
	otherAccessDigest, otherRefreshDigest := sha256.Sum256([]byte(uuid.NewString())), sha256.Sum256([]byte(uuid.NewString()))
	testDevices = append(testDevices, otherDeviceID)
	testSessions = append(testSessions, otherSessionID)
	if err = insertPasswordTestSession(ctx, db, nik, otherDeviceID, otherSessionID, otherAccessDigest, otherRefreshDigest, now); err != nil {
		t.Fatal("other-device session fixture failed")
	}
	returnedEmail, err := repo.ChangePassword(ctx, changeAccessDigest, current, changed, now, hasher.Verify, hasher.Hash)
	if err != nil || returnedEmail != email {
		t.Fatal("password change repository operation failed")
	}
	var currentRevoked, changedHash string
	if err = db.QueryRowContext(ctx, `SELECT CASE WHEN RevokedAt IS NULL THEN 'active' ELSE 'revoked' END FROM dbo.tbl_account_session WHERE SessionID=@p1`, changeSessionID).Scan(&currentRevoked); err != nil || currentRevoked != "active" {
		t.Fatal("password change did not preserve current session")
	}
	if err = db.QueryRowContext(ctx, `SELECT CASE WHEN RevokedAt IS NULL THEN 'active' ELSE 'revoked' END FROM dbo.tbl_account_session WHERE SessionID=@p1`, otherSessionID).Scan(&currentRevoked); err != nil || currentRevoked != "revoked" {
		t.Fatal("password change did not revoke the other session")
	}
	if err = db.QueryRowContext(ctx, `SELECT PasswordHash FROM dbo.tbl_account WHERE NIK=@p1`, nik).Scan(&changedHash); err != nil {
		t.Fatal("changed password state could not be read")
	}
	if ok, e := hasher.Verify(changed, changedHash, pepper.ActiveVersion); e != nil || !ok {
		t.Fatal("password change hash did not verify")
	}

	resetSessionID, resetDeviceID := uuid.NewString(), uuid.NewString()
	resetAccessDigest, resetRefreshDigest := sha256.Sum256([]byte(uuid.NewString())), sha256.Sum256([]byte(uuid.NewString()))
	testDevices = append(testDevices, resetDeviceID)
	testSessions = append(testSessions, resetSessionID)
	if err = insertPasswordTestSession(ctx, db, nik, resetDeviceID, resetSessionID, resetAccessDigest, resetRefreshDigest, now.Add(2*time.Second)); err != nil {
		t.Fatal("reset session fixture failed")
	}
	if err = repo.CompletePasswordReset(ctx, secondDigest, resetPassword, now.Add(3*time.Second), hasher.Hash); err != nil {
		t.Fatal("password reset completion failed")
	}
	if err = repo.CompletePasswordReset(ctx, secondDigest, resetPassword, now.Add(4*time.Second), hasher.Hash); !errors.Is(err, domain.ErrPasswordResetTokenInvalid) {
		t.Fatal("completed reset token was reusable")
	}
	var revokedCount int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account_session WHERE SessionID IN (@p1,@p2,@p3) AND RevokedAt IS NOT NULL`, changeSessionID, otherSessionID, resetSessionID).Scan(&revokedCount); err != nil || revokedCount != 3 {
		t.Fatal("password reset did not revoke all test sessions")
	}
	var resetHash string
	if err = db.QueryRowContext(ctx, `SELECT PasswordHash FROM dbo.tbl_account WHERE NIK=@p1`, nik).Scan(&resetHash); err != nil {
		t.Fatal("reset password state could not be read")
	}
	if ok, e := hasher.Verify(resetPassword, resetHash, pepper.ActiveVersion); e != nil || !ok {
		t.Fatal("reset password hash did not verify")
	}

	quotaEmail := "t0409-" + uuid.NewString() + "@example.invalid"
	quotaTime := now.Add(5 * time.Second)
	for i := 0; i < 3; i++ {
		id := uuid.NewString()
		requestIDs = append(requestIDs, id)
		if _, err = repo.IssuePasswordReset(ctx, quotaEmail, id, sha256.Sum256([]byte(uuid.NewString())), quotaTime.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("accepted fixed-window request %d failed: %v", i+1, err)
		}
	}
	if _, err = repo.IssuePasswordReset(ctx, quotaEmail, uuid.NewString(), sha256.Sum256([]byte(uuid.NewString())), quotaTime.Add(4*time.Second)); !errors.Is(err, domain.ErrPasswordResetRateLimited) {
		t.Fatal("fourth fixed-window reset request was not limited")
	}
}

func testSetting(name string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	data, err := os.ReadFile(".env")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(strings.TrimPrefix(line, "\ufeff")), "=")
		if ok && strings.TrimSpace(key) == name {
			return strings.Trim(strings.TrimSpace(value), "\"'")
		}
	}
	return ""
}

func insertPasswordTestSession(ctx context.Context, db *sql.DB, nik, deviceID, sessionID string, accessDigest, refreshDigest [32]byte, now time.Time) error {
	refreshID := uuid.NewString()
	if _, err := db.ExecContext(ctx, `INSERT INTO dbo.tbl_account_device (DeviceID,NIK,DeviceIdentifier,DeviceName,DeviceType,OperatingSystem,CreatedAt) VALUES (@p1,@p2,@p3,'Synthetic Integration','Test','Go',@p4)`, deviceID, nik, deviceID, now); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO dbo.tbl_account_session (SessionID,NIK,DeviceID,AccessTokenHash,AccessTokenExpiresAt,CreatedAt,LastActiveAt,RefreshExpiresAt) VALUES (@p1,@p2,@p3,@p4,@p5,@p6,@p6,@p7)`, sessionID, nik, deviceID, accessDigest[:], now.Add(time.Hour), now, now.Add(24*time.Hour)); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `INSERT INTO dbo.tbl_account_refresh_token (RefreshTokenID,SessionID,NIK,TokenHash,CreatedAt,ExpiresAt) VALUES (@p1,@p2,@p3,@p4,@p5,@p6)`, refreshID, sessionID, nik, refreshDigest[:], now, now.Add(24*time.Hour))
	return err
}
