package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type activationTestState struct {
	statements []string
	committed  bool
	noHash     bool
}
type activationTestConnector struct{ state *activationTestState }

func (c activationTestConnector) Connect(context.Context) (driver.Conn, error) {
	return &activationTestConn{state: c.state}, nil
}
func (c activationTestConnector) Driver() driver.Driver { return activationTestDriver(c) }

type activationTestDriver struct{ state *activationTestState }

func (d activationTestDriver) Open(string) (driver.Conn, error) {
	return &activationTestConn{state: d.state}, nil
}

type activationTestConn struct{ state *activationTestState }

func (*activationTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare unsupported")
}
func (*activationTestConn) Close() error { return nil }
func (c *activationTestConn) Begin() (driver.Tx, error) {
	return &activationTestTx{state: c.state}, nil
}
func (c *activationTestConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return c.Begin()
}
func (c *activationTestConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if strings.Contains(q, "OUTPUT INSERTED.AuditEventID") && len(args) == 7 {
		if _, err := c.ExecContext(ctx, q, args); err != nil {
			return nil, err
		}
		return auditFixtureRows(int64(len(c.state.statements)), args[0].Value.(string), args[4].Value.(string), args[5].Value, args[6].Value), nil
	}
	switch {
	case strings.Contains(q, "SELECT a.NIK,a.PasswordHash"):
		hash, version := driver.Value("stored-hash"), driver.Value(int64(1))
		if c.state.noHash {
			hash, version = nil, nil
		}
		return &activationTestRows{columns: []string{"nik", "hash", "version", "activation", "status"}, values: []driver.Value{"synthetic", hash, version, nil, int64(1)}}, nil
	case strings.Contains(q, "SELECT CONVERT(varchar(36), ActivationID)"):
		return &activationTestRows{columns: []string{"id"}, values: []driver.Value{"623e4567-e89b-42d3-a456-426614174000"}}, nil
	default:
		return nil, errors.New("unexpected query")
	}
}

func TestStartAllowsPreparedAccountWithoutPersonalPasswordHash(t *testing.T) {
	state := &activationTestState{noHash: true}
	db := sql.OpenDB(activationTestConnector{state: state})
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	repo, _ := NewActivationRepository(db)
	now := time.Now().UTC()
	_, err := repo.StartOrRotate(context.Background(), "synthetic", "new-id", [32]byte{}, now, now.Add(5*time.Minute), func(_ string, _ uint16) (bool, error) { return true, nil })
	if err != nil || !state.committed {
		t.Fatal("prepared account without a personal password hash was rejected")
	}
}
func (c *activationTestConn) ExecContext(_ context.Context, q string, _ []driver.NamedValue) (driver.Result, error) {
	c.state.statements = append(c.state.statements, q)
	return driver.RowsAffected(1), nil
}

type activationTestTx struct{ state *activationTestState }

func (t *activationTestTx) Commit() error { t.state.committed = true; return nil }
func (*activationTestTx) Rollback() error { return nil }

type activationTestRows struct {
	columns []string
	values  []driver.Value
	read    bool
}

func (r *activationTestRows) Columns() []string { return r.columns }
func (*activationTestRows) Close() error        { return nil }
func (r *activationTestRows) Next(dest []driver.Value) error {
	if r.read {
		return io.EOF
	}
	r.read = true
	copy(dest, r.values)
	return nil
}

func TestStartOrRotateRequiresTemporaryPasswordBeforeRotation(t *testing.T) {
	for _, tc := range []struct {
		name       string
		matched    bool
		wantError  error
		wantUpdate bool
	}{{"incorrect", false, ErrActivationPasswordInvalid, false}, {"correct", true, nil, true}} {
		t.Run(tc.name, func(t *testing.T) {
			state := &activationTestState{}
			db := sql.OpenDB(activationTestConnector{state: state})
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewActivationRepository(db)
			now := time.Now().UTC()
			var digest [sha256.Size]byte
			_, err := repo.StartOrRotate(context.Background(), "synthetic", "new-id", digest, now, now.Add(5*time.Minute), func(hash string, version uint16) (bool, error) {
				if hash != "stored-hash" || version != 1 {
					t.Fatal("incorrect stored verifier")
				}
				return tc.matched, nil
			})
			if !errors.Is(err, tc.wantError) || !state.committed {
				t.Fatalf("error=%v committed=%v", err, state.committed)
			}
			updated := false
			for _, q := range state.statements {
				if strings.Contains(q, "UPDATE dbo.tbl_account_activation") {
					updated = true
				}
			}
			if updated != tc.wantUpdate {
				t.Fatalf("credential rotation=%v, want %v", updated, tc.wantUpdate)
			}
			if tc.wantUpdate {
				joined := strings.Join(state.statements, "\n")
				if !strings.Contains(joined, "VerifiedEmail = NULL, EmailVerifiedAt = NULL") || !strings.Contains(joined, "Status='Invalidated'") {
					t.Fatal("credential rotation retained OTP proof or an active OTP")
				}
				if strings.Contains(joined, "ResendCount = 0") || strings.Contains(joined, "LastSentAt = NULL") {
					t.Fatal("credential rotation bypassed OTP resend restrictions")
				}
			}
		})
	}
}
