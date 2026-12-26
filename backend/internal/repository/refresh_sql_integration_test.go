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

func TestSyntheticRefreshSQLServer(t *testing.T) {
	if os.Getenv("AUTH_SQL_INTEGRATION") != "1" {
		t.Skip("explicit synthetic integration opt-in required")
	}
	t.Chdir("../..")
	startup, err := config.LoadStartup()
	if err != nil || startup.Environment != "development" || startup.Database.Name != "Koperasi" {
		t.Fatal("expected Development Koperasi")
	}
	nik := os.Getenv("TEST_NIK")
	if nik == "" {
		t.Fatal("synthetic member required")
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
	var ready int
	err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account a JOIN dbo.dbAnggota m ON m.NIK=a.NIK WHERE a.NIK=@p1 AND m.Status=1 AND a.ActivationDate IS NOT NULL AND a.EmailVerifiedAt IS NOT NULL AND a.PasswordHash IS NOT NULL AND a.PasswordPepperVersion IS NOT NULL AND a.FailedLoginAttempts=0 AND a.LockedUntil IS NULL AND NOT EXISTS (SELECT 1 FROM dbo.tbl_account_session s WHERE s.NIK=a.NIK AND s.RevokedAt IS NULL AND s.RefreshExpiresAt>SYSUTCDATETIME())`, nik).Scan(&ready)
	if err != nil || ready != 1 {
		t.Fatal("synthetic member is not prepared or has active sessions")
	}
	now := time.Now().UTC()
	newTokens := func(at time.Time) domain.SessionTokenHashes {
		return domain.SessionTokenHashes{Access: sha256.Sum256([]byte(uuid.NewString())), Refresh: sha256.Sum256([]byte(uuid.NewString())), RefreshID: uuid.NewString(), AccessExpiresAt: at.Add(15 * time.Minute), RefreshExpiresAt: at.Add(24 * time.Hour)}
	}
	fixtures := make([]domain.NewLoginSession, 2)
	for i := range fixtures {
		id := uuid.NewString()
		fixtures[i] = domain.NewLoginSession{DeviceID: id, SessionID: uuid.NewString(), Device: domain.LoginDevice{Identifier: id, Name: "Synthetic", Type: "Test", OperatingSystem: "Test"}, Tokens: newTokens(now)}
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), time.Minute)
		defer stop()
		for _, f := range fixtures {
			for _, q := range []string{`DELETE FROM dbo.tbl_account_refresh_token WHERE NIK=@p1 AND SessionID=@p2`, `DELETE FROM dbo.tbl_account_session WHERE NIK=@p1 AND SessionID=@p2`} {
				if _, err := db.ExecContext(cleanup, q, nik, f.SessionID); err != nil {
					t.Error("synthetic session cleanup failed")
				}
			}
			if _, err := db.ExecContext(cleanup, `DELETE FROM dbo.tbl_account_device WHERE NIK=@p1 AND DeviceID=@p2`, nik, f.DeviceID); err != nil {
				t.Error("synthetic device cleanup failed")
			}
		}
	})
	repo, _ := NewSessionRepository(db)
	verify := func(string, uint16) (bool, string, uint16, error) { return true, "", 0, nil }
	for _, f := range fixtures {
		if err := repo.CreateLogin(ctx, nik, f, now, verify); err != nil {
			t.Fatal("synthetic login setup failed")
		}
	}
	expiredAt := now.Add(48 * time.Hour)
	if err := repo.RotateRefresh(ctx, fixtures[0].Tokens.Refresh, newTokens(expiredAt), expiredAt); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Error("expired token not rejected")
	}
	rotated := newTokens(now)
	if err := repo.RotateRefresh(ctx, fixtures[0].Tokens.Refresh, rotated, now); err != nil {
		t.Fatal("rotation failed")
	}
	if _, err := repo.ValidateAccess(ctx, rotated.Access, now); err != nil {
		t.Error("new access token invalid")
	}
	if err := repo.RotateRefresh(ctx, fixtures[0].Tokens.Refresh, newTokens(now), now); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Error("reuse not rejected")
	}
	if _, err := repo.ValidateAccess(ctx, rotated.Access, now); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Error("reuse did not revoke session")
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repo.RotateRefresh(ctx, fixtures[1].Tokens.Refresh, newTokens(now), now)
		}()
	}
	wg.Wait()
	close(results)
	success, reuse := 0, 0
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, domain.ErrSessionInvalid) {
			reuse++
		} else {
			t.Error("concurrent refresh returned unexpected error")
		}
	}
	if success != 1 || reuse != 1 {
		t.Error("concurrent reuse handling failed")
	}
}
