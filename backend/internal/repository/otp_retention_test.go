package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type retentionTestState struct {
	queries               []string
	args                  [][]driver.NamedValue
	failDelete            bool
	committed, rolledBack bool
	rollbackErr           error
}

func TestOTPRetentionCarriesOnlyAvailableCorrelation(t *testing.T) {
	for _, id := range []string{"", auditTestRequestID} {
		state := &retentionTestState{}
		db := sql.OpenDB(retentionTestConnector{state: state})
		t.Cleanup(func() {
			if err := db.Close(); err != nil {
				t.Error(err)
			}
		})
		repo, err := NewOTPRetentionRepository(db)
		if err != nil {
			t.Fatal(err)
		}
		ctx := domain.WithRequestID(context.Background(), id)
		if _, err = repo.ExpireAndDelete(ctx, time.Now()); err != nil {
			t.Fatal(err)
		}
		if len(state.args[0]) != 2 || state.args[0][1].Value != id || !strings.Contains(state.queries[0], "NULLIF(@p2,'')") {
			t.Fatal("OTP maintenance correlation did not remain optional and parameterized")
		}
	}
}

type retentionTestConnector struct{ state *retentionTestState }

func (c retentionTestConnector) Connect(context.Context) (driver.Conn, error) {
	return &retentionTestConn{state: c.state}, nil
}
func (c retentionTestConnector) Driver() driver.Driver { return retentionTestDriver(c) }

type retentionTestDriver struct{ state *retentionTestState }

func (d retentionTestDriver) Open(string) (driver.Conn, error) {
	return &retentionTestConn{state: d.state}, nil
}

type retentionTestConn struct{ state *retentionTestState }

func (*retentionTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare unsupported")
}
func (*retentionTestConn) Close() error                { return nil }
func (c *retentionTestConn) Begin() (driver.Tx, error) { return &retentionTestTx{state: c.state}, nil }
func (c *retentionTestConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return c.Begin()
}
func (c *retentionTestConn) ExecContext(_ context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	c.state.queries = append(c.state.queries, q)
	c.state.args = append(c.state.args, append([]driver.NamedValue(nil), args...))
	if c.state.failDelete && strings.Contains(q, "DELETE FROM") {
		return nil, errors.New("synthetic failure")
	}
	return driver.RowsAffected(2), nil
}

func (c *retentionTestConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if !strings.Contains(q, "OUTPUT INSERTED.AuditEventID") {
		return nil, errors.New("unexpected retention query")
	}
	if _, err := c.ExecContext(ctx, q, args); err != nil {
		return nil, err
	}
	return auditFixtureRows(1, "OTPExpired", "Failed", "Expired", args[1].Value), nil
}

type retentionTestTx struct{ state *retentionTestState }

func (t *retentionTestTx) Commit() error   { t.state.committed = true; return nil }
func (t *retentionTestTx) Rollback() error { t.state.rolledBack = true; return t.state.rollbackErr }

func TestOTPRetentionUsesTerminalCutoffAndAtomicTransaction(t *testing.T) {
	for _, fail := range []bool{false, true} {
		state := &retentionTestState{failDelete: fail}
		db := sql.OpenDB(retentionTestConnector{state: state})
		repo, err := NewOTPRetentionRepository(db)
		if err != nil {
			t.Fatal(err)
		}
		now := time.Date(2026, 12, 26, 5, 0, 0, 0, time.UTC)
		count, err := repo.ExpireAndDelete(context.Background(), now)
		if fail {
			if err == nil || !state.rolledBack || state.committed {
				t.Fatal("delete failure did not roll back")
			}
		} else if err != nil || count != 2 || !state.committed {
			t.Fatal("retention did not commit")
		}
		if len(state.queries) != 2 || !strings.Contains(state.queries[0], "Status='Active'") || !strings.Contains(state.queries[0], "OTPExpired") || !strings.Contains(state.queries[1], "TerminalAt < @p1") || strings.Contains(state.queries[1], "'Active'") {
			t.Fatal("retention query did not enforce terminal status and audit")
		}
		cutoff, ok := state.args[1][0].Value.(time.Time)
		if !ok || !cutoff.Equal(now.Add(-90*24*time.Hour)) {
			t.Fatal("retention cutoff incorrect")
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOTPRetentionReportsRollbackFailure(t *testing.T) {
	rollbackErr := errors.New("synthetic rollback failure")
	state := &retentionTestState{failDelete: true, rollbackErr: rollbackErr}
	db := sql.OpenDB(retentionTestConnector{state: state})
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	repo, _ := NewOTPRetentionRepository(db)
	if _, err := repo.ExpireAndDelete(context.Background(), time.Now()); !errors.Is(err, rollbackErr) {
		t.Fatal("rollback failure was not reported")
	}
}

func TestOTPRetentionMirrorsOnlyCommittedExpiry(t *testing.T) {
	for _, failDelete := range []bool{false, true} {
		state := &retentionTestState{failDelete: failDelete}
		db := sql.OpenDB(retentionTestConnector{state: state})
		var events []domain.AuthenticationAuditEvent
		repo, _ := NewOTPRetentionRepository(db, func(_ context.Context, event domain.AuthenticationAuditEvent) {
			if !state.committed {
				t.Fatal("expiry mirrored before commit")
			}
			events = append(events, event)
		})
		_, err := repo.ExpireAndDelete(context.Background(), time.Now())
		if failDelete {
			if err == nil || len(events) != 0 || state.committed {
				t.Fatal("rolled-back expiry was mirrored")
			}
		} else if err != nil || len(events) != 1 || events[0].Type != "OTPExpired" || events[0].RequestID != "" {
			t.Fatal("committed background expiry lost optional correlation")
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
