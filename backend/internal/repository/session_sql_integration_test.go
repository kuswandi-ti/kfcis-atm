//go:build integration

package repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/database"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

// This opt-in test uses only synthetic accounts and removes its exact devices,
// sessions, and tokens. The append-only audit entries are deliberately retained.
func TestSyntheticSessionOwnershipAndLimitSQLServer(t *testing.T) {
	if os.Getenv("AUTH_SQL_INTEGRATION") != "1" {
		t.Skip("explicit synthetic integration opt-in required")
	}
	t.Chdir("../..")
	startup, err := config.LoadStartup()
	if err != nil || startup.Environment != "development" || startup.Database.Name != "Koperasi" {
		t.Fatal("expected Development Koperasi configuration")
	}
	nik1, nik2 := os.Getenv("TEST_NIK"), os.Getenv("TEST_NIK_2")
	if nik1 == "" || nik2 == "" || nik1 == nik2 {
		t.Fatal("two distinct synthetic member identifiers required")
	}
	db, err := database.OpenSQLServer(startup.Database)
	if err != nil {
		t.Fatal("database setup failed")
	}
	t.Cleanup(func() {
		if db.Close() != nil {
			t.Error("database close failed")
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	for _, nik := range []string{nik1, nik2} {
		var ready int
		err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account a JOIN dbo.dbAnggota m ON m.NIK=a.NIK WHERE a.NIK=@p1 AND m.Status=1 AND a.ActivationDate IS NOT NULL AND a.EmailVerifiedAt IS NOT NULL AND a.PasswordHash IS NOT NULL AND a.PasswordPepperVersion IS NOT NULL AND a.FailedLoginAttempts=0 AND a.LockedUntil IS NULL AND NOT EXISTS (SELECT 1 FROM dbo.tbl_account_session s WHERE s.NIK=a.NIK AND s.RevokedAt IS NULL AND s.RefreshExpiresAt>SYSUTCDATETIME())`, nik).Scan(&ready)
		if err != nil || ready != 1 {
			t.Fatal("synthetic member is not prepared or has active sessions")
		}
	}
	type fixture struct {
		nik     string
		session domain.NewLoginSession
	}
	fixtures := make([]fixture, 7)
	now := time.Now().UTC()
	for i := range fixtures {
		nik := nik1
		if i == 6 {
			nik = nik2
		}
		deviceID, sessionID, refreshID := uuid.NewString(), uuid.NewString(), uuid.NewString()
		fixtures[i] = fixture{nik: nik, session: domain.NewLoginSession{DeviceID: deviceID, SessionID: sessionID, Device: domain.LoginDevice{Identifier: deviceID, Name: "Synthetic", Type: "Test", OperatingSystem: "Test"}, Tokens: domain.SessionTokenHashes{Access: sha256.Sum256([]byte(uuid.NewString())), Refresh: sha256.Sum256([]byte(uuid.NewString())), RefreshID: refreshID, AccessExpiresAt: now.Add(15 * time.Minute), RefreshExpiresAt: now.Add(24 * time.Hour)}}}
	}
	t.Cleanup(func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), time.Minute)
		defer stop()
		for _, f := range fixtures {
			for _, q := range []string{
				`DELETE FROM dbo.tbl_account_refresh_token WHERE NIK=@p1 AND SessionID=@p2`,
				`DELETE FROM dbo.tbl_account_session WHERE NIK=@p1 AND SessionID=@p2`,
			} {
				if _, err := db.ExecContext(cleanupCtx, q, f.nik, f.session.SessionID); err != nil {
					t.Error("synthetic session cleanup failed")
				}
			}
			if _, err := db.ExecContext(cleanupCtx, `DELETE FROM dbo.tbl_account_device WHERE NIK=@p1 AND DeviceID=@p2`, f.nik, f.session.DeviceID); err != nil {
				t.Error("synthetic device cleanup failed")
			}
		}
	})
	repo, err := NewSessionRepository(db)
	if err != nil {
		t.Fatal("repository setup failed")
	}
	verify := func(string, uint16) (bool, string, uint16, error) { return true, "", 0, nil }
	for i := 0; i < 4; i++ {
		if err := repo.CreateLogin(ctx, nik1, fixtures[i].session, now, verify); err != nil {
			t.Fatal("synthetic login setup failed")
		}
	}
	if err := repo.CreateLogin(ctx, nik2, fixtures[6].session, now, verify); err != nil {
		t.Fatal("second synthetic login setup failed")
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 4; i < 6; i++ {
		wg.Add(1)
		go func(f fixture) { defer wg.Done(); results <- repo.CreateLogin(ctx, f.nik, f.session, now, verify) }(fixtures[i])
	}
	wg.Wait()
	close(results)
	accepted, limited := 0, 0
	for err := range results {
		if err == nil {
			accepted++
		} else if errors.Is(err, domain.ErrDeviceLimit) {
			limited++
		} else {
			t.Error("concurrent login returned an unexpected error")
		}
	}
	if accepted != 1 || limited != 1 {
		t.Error("concurrent fifth and sixth devices not enforced")
	}
	if err := repo.LogoutDevices(ctx, fixtures[0].session.Tokens.Access, fixtures[6].session.DeviceID, false, now); !errors.Is(err, domain.ErrDeviceNotFound) {
		t.Error("cross-account device logout not rejected")
	}
	if _, err := repo.ValidateAccess(ctx, fixtures[6].session.Tokens.Access, now); err != nil {
		t.Error("other account session was affected")
	}

}
