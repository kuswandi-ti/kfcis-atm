package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type criticalSessionState struct {
	rows                   [][]driver.Value
	queryResults           [][][]driver.Value
	queryFailureAt         int
	queries                []string
	execs                  []string
	execArgs               [][]driver.NamedValue
	failExec               bool
	failAt                 int
	beginErr               error
	commitErr              error
	committed              bool
	rolledBack             bool
	auditSeq               int64
	revocations            [][][]driver.Value
	auditOverride          [][]driver.Value
	currentTx              *criticalSessionTx
	persistedAudits        []domain.AuthenticationAuditEvent
	committedStatements    []string
	deliverySubject        *string
	auditIterationErr      error
	revocationIterationErr error
}
type criticalSessionConnector struct{ state *criticalSessionState }

func (c criticalSessionConnector) Connect(context.Context) (driver.Conn, error) {
	return &criticalSessionConn{state: c.state}, nil
}
func (c criticalSessionConnector) Driver() driver.Driver { return criticalSessionDriver(c) }

type criticalSessionDriver struct{ state *criticalSessionState }

func (d criticalSessionDriver) Open(string) (driver.Conn, error) {
	return &criticalSessionConn{state: d.state}, nil
}

type criticalSessionConn struct{ state *criticalSessionState }

func (*criticalSessionConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare unsupported")
}
func (*criticalSessionConn) Close() error { return nil }
func (c *criticalSessionConn) Begin() (driver.Tx, error) {
	if c.state.beginErr != nil {
		return nil, c.state.beginErr
	}
	tx := &criticalSessionTx{state: c.state}
	c.state.currentTx = tx
	return tx, nil
}
func (c *criticalSessionConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return c.Begin()
}
func (c *criticalSessionConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if strings.HasPrefix(q, "UPDATE dbo.tbl_account_password_reset SET DeliveryStatus") {
		if _, err := c.ExecContext(ctx, q, args); err != nil {
			return nil, err
		}
		var values [][]driver.Value
		if c.state.deliverySubject != nil {
			values = [][]driver.Value{{*c.state.deliverySubject}}
		}
		return &fixtureRows{columns: []string{"NIK"}, values: values}, nil
	}
	if strings.Contains(q, "OUTPUT INSERTED.AuditEventID") {
		if _, err := c.ExecContext(ctx, q, args); err != nil {
			return nil, err
		}
		c.state.auditSeq++
		if c.state.auditOverride != nil {
			return &fixtureRows{columns: []string{"id", "at", "type", "outcome", "category", "request"}, values: c.state.auditOverride, iterationError: c.state.auditIterationErr}, nil
		}
		if len(args) == 7 {
			event := domain.AuthenticationAuditEvent{ID: c.state.auditSeq, OccurredAt: time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), Type: args[0].Value.(string), Outcome: args[4].Value.(string), FailureCategory: args[5].Value.(string), RequestID: args[6].Value.(string)}
			if c.state.currentTx != nil {
				c.state.currentTx.audits = append(c.state.currentTx.audits, event)
			}
			return auditFixtureRows(event.ID, event.Type, event.Outcome, event.FailureCategory, event.RequestID), nil
		}
		if strings.Contains(q, "PasswordChangeEmailFailed") && len(args) == 2 {
			event := domain.AuthenticationAuditEvent{ID: c.state.auditSeq, OccurredAt: time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), Type: "PasswordChangeEmailFailed", Outcome: "Failed", FailureCategory: "EmailDelivery", RequestID: args[1].Value.(string)}
			if c.state.currentTx != nil {
				c.state.currentTx.audits = append(c.state.currentTx.audits, event)
			}
			return auditFixtureRows(c.state.auditSeq, "PasswordChangeEmailFailed", "Failed", "EmailDelivery", args[1].Value), nil
		}
		return nil, errors.New("unexpected audit projection")
	}
	if strings.Contains(q, "OUTPUT INSERTED.NIK") {
		if _, err := c.ExecContext(ctx, q, args); err != nil {
			return nil, err
		}
		var values [][]driver.Value
		if len(c.state.revocations) > 0 {
			values = c.state.revocations[0]
			c.state.revocations = c.state.revocations[1:]
		}
		return &fixtureRows{columns: []string{"NIK", "DeviceID", "SessionID"}, values: values, iterationError: c.state.revocationIterationErr}, nil
	}
	c.state.queries = append(c.state.queries, q)
	if c.state.queryFailureAt > 0 && len(c.state.queries) == c.state.queryFailureAt {
		return nil, errors.New("synthetic query failure")
	}
	if len(c.state.queryResults) > 0 {
		values := c.state.queryResults[0]
		c.state.queryResults = c.state.queryResults[1:]
		cols := []string{"value"}
		if len(values) > 0 {
			cols = make([]string, len(values[0]))
			for i := range cols {
				cols[i] = fmt.Sprintf("c%d", i)
			}
		}
		return &fixtureRows{columns: cols, values: values}, nil
	}
	if len(c.state.rows) == 0 {
		return nil, errors.New("unexpected query")
	}
	row := c.state.rows[0]
	c.state.rows = c.state.rows[1:]
	if row == nil {
		return &fixtureRows{columns: []string{"value"}}, nil
	}
	cols := make([]string, len(row))
	for i := range cols {
		cols[i] = fmt.Sprintf("c%d", i)
	}
	return &fixtureRows{columns: cols, values: [][]driver.Value{row}}, nil
}
func (c *criticalSessionConn) ExecContext(_ context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	c.state.execs = append(c.state.execs, q)
	c.state.execArgs = append(c.state.execArgs, append([]driver.NamedValue(nil), args...))
	if c.state.failExec || (c.state.failAt > 0 && len(c.state.execs) == c.state.failAt) {
		return nil, errors.New("synthetic database error")
	}
	if tx := c.state.currentTx; tx != nil {
		tx.statements = append(tx.statements, q)
		if q == "SAVE TRANSACTION before_device_changes" {
			tx.savedStatements = len(tx.statements)
			tx.savedAudits = len(tx.audits)
		}
		if q == "ROLLBACK TRANSACTION before_device_changes" {
			tx.statements = tx.statements[:tx.savedStatements]
			tx.audits = tx.audits[:tx.savedAudits]
		}
	}
	return driver.RowsAffected(1), nil
}

type criticalSessionTx struct {
	state                        *criticalSessionState
	statements                   []string
	audits                       []domain.AuthenticationAuditEvent
	savedStatements, savedAudits int
}

func (t *criticalSessionTx) Commit() error {
	if t.state.commitErr != nil {
		return t.state.commitErr
	}
	t.state.committed = true
	t.state.persistedAudits = append(t.state.persistedAudits, t.audits...)
	t.state.committedStatements = append(t.state.committedStatements, t.statements...)
	t.state.currentTx = nil
	return nil
}
func (t *criticalSessionTx) Rollback() error {
	t.state.rolledBack = true
	t.state.currentTx = nil
	return nil
}

func TestRefreshTransactionReuseExpiryAndInactive(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name      string
		used      driver.Value
		member    int64
		expired   bool
		fail      bool
		want      error
		committed bool
		execs     int
	}{
		{"rotation", nil, 1, false, false, nil, true, 4},
		{"reuse", now, 1, false, false, domain.ErrSessionInvalid, true, 3},
		{"expired", nil, 1, true, false, domain.ErrSessionInvalid, true, 1},
		{"inactive", nil, 2, false, false, domain.ErrMemberInactive, true, 2},
		{"database failure", nil, 1, false, true, nil, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{{"token-id", "session-id", "synthetic", tc.used, nil, nil, tc.member, tc.expired}}, failExec: tc.fail}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewSessionRepository(db)
			next := domain.SessionTokenHashes{RefreshID: "new-id", AccessExpiresAt: now.Add(15 * time.Minute), RefreshExpiresAt: now.Add(30 * 24 * time.Hour)}
			err := repo.RotateRefresh(correlatedTestContext(), [sha256.Size]byte{}, next, now)
			if tc.fail {
				if err == nil {
					t.Fatal("database error hidden")
				}
			} else if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if state.committed != tc.committed || len(state.execs) != tc.execs {
				t.Fatalf("committed=%v, statements=%d", state.committed, len(state.execs))
			}
			if !tc.committed && !state.rolledBack {
				t.Fatal("transaction not rolled back")
			}
			if tc.name == "reuse" && (!strings.Contains(state.execs[0], "RefreshReuse") || !strings.Contains(state.execs[1], "tbl_account_refresh_token")) {
				t.Fatal("reuse did not revoke session and tokens")
			}
		})
	}
}

func TestDeviceLogoutChecksOwnershipAndCurrentSession(t *testing.T) {
	now := time.Now().UTC()
	caller := "623e4567-e89b-42d3-a456-426614174000"
	other := "723e4567-e89b-42d3-a456-426614174000"
	for _, tc := range []struct {
		name      string
		targetRow []driver.Value
		want      error
		committed bool
	}{
		{"other account", nil, domain.ErrDeviceNotFound, true},
		{"current device", []driver.Value{caller}, domain.ErrCannotRevokeCurrent, true},
		{"own other device", []driver.Value{other}, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "session-id", caller, nil, int64(1), false}, tc.targetRow}}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewSessionRepository(db)
			err := repo.LogoutDevices(correlatedTestContext(), [sha256.Size]byte{}, other, false, now)
			if !errors.Is(err, tc.want) || state.committed != tc.committed {
				t.Fatalf("error=%v committed=%v", err, state.committed)
			}
			if len(state.queries) != 2 || !strings.Contains(state.queries[1], "NIK=@p2") {
				t.Fatal("ownership check missing")
			}
			if tc.want != nil {
				assertOnlyAuditCommitted(t, state)
			}
			if tc.want == nil && (len(state.execs) != 3 || !strings.Contains(state.execs[0], "SessionID<>@p4")) {
				t.Fatal("caller session exclusion missing")
			}
		})
	}
}

func TestValidateAccessRevokesInactiveAndRejectsExpiredSessions(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name    string
		member  int64
		revoked driver.Value
		expired bool
		fail    bool
		want    error
		commit  bool
		execs   int
	}{
		{"valid", 1, nil, false, false, nil, true, 2},
		{"expired", 1, nil, true, false, domain.ErrSessionInvalid, true, 1},
		{"revoked", 1, now, false, false, domain.ErrSessionInvalid, true, 1},
		{"inactive", 2, nil, false, false, domain.ErrMemberInactive, true, 2},
		{"database failure", 1, nil, false, true, nil, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "session-id", "device-id", now.Add(time.Minute), tc.revoked, tc.member, tc.expired}}, failExec: tc.fail}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewSessionRepository(db)
			_, err := repo.ValidateAccess(correlatedTestContext(), [32]byte{}, now)
			if tc.fail {
				if err == nil {
					t.Fatal("database failure hidden")
				}
			} else if !errors.Is(err, tc.want) {
				t.Fatalf("unexpected error: %v", err)
			}
			if state.committed != tc.commit || len(state.execs) != tc.execs {
				t.Fatal("unexpected transaction behavior")
			}
			if tc.name == "inactive" && !strings.Contains(state.execs[0], "MemberInactive") {
				t.Fatal("inactive sessions were not revoked")
			}
		})
	}
}

func TestLogoutCurrentIsIdempotentAndRevokesRefreshTokens(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name    string
		revoked driver.Value
		expired bool
		want    error
		commit  bool
		execs   int
	}{
		{"active", nil, false, nil, true, 3}, {"already revoked", now, false, nil, true, 1}, {"expired", nil, true, domain.ErrSessionInvalid, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{{"session-id", "synthetic", tc.revoked, tc.expired}}}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewSessionRepository(db)
			err := repo.LogoutCurrent(correlatedTestContext(), [32]byte{}, now)
			if !errors.Is(err, tc.want) || state.committed != tc.commit || len(state.execs) != tc.execs {
				t.Fatalf("error=%v committed=%v statements=%d", err, state.committed, len(state.execs))
			}
			if tc.name == "active" && !strings.Contains(state.execs[1], "tbl_account_refresh_token") {
				t.Fatal("refresh token not revoked")
			}
		})
	}
}

func TestCreateLoginSecurityAndDeviceLimit(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name      string
		member    int64
		activated driver.Value
		locked    bool
		matched   bool
		active    int64
		want      error
		commit    bool
	}{
		{"success", 1, now, false, true, 0, nil, true},
		{"wrong password", 1, now, false, false, 0, domain.ErrInvalidCredentials, true},
		{"inactive", 2, now, false, true, 0, domain.ErrMemberInactive, true},
		{"locked", 1, now, true, true, 0, domain.ErrAccountLocked, true},
		{"not activated", 1, nil, false, true, 0, domain.ErrAccountNotActivated, true},
		{"sixth device", 1, now, false, true, 5, domain.ErrDeviceLimit, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "hash", int64(1), tc.activated, now, int64(0), nil, tc.member, tc.locked}, nil, {tc.active}}}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewSessionRepository(db)
			session := domain.NewLoginSession{DeviceID: "device", SessionID: "session", Device: domain.LoginDevice{Identifier: "identifier"}, Tokens: domain.SessionTokenHashes{RefreshID: "refresh", AccessExpiresAt: now.Add(time.Minute), RefreshExpiresAt: now.Add(time.Hour)}}
			err := repo.CreateLogin(correlatedTestContext(), "synthetic", session, now, func(string, uint16) (bool, string, uint16, error) { return tc.matched, "", 0, nil })
			if !errors.Is(err, tc.want) || state.committed != tc.commit {
				t.Fatalf("error=%v committed=%v", err, state.committed)
			}
			joined := strings.Join(state.execs, "\n")
			if tc.name == "sixth device" && (!strings.Contains(joined, "ROLLBACK TRANSACTION before_device_changes") || strings.Contains(joined, "INSERT INTO dbo.tbl_account_session")) {
				t.Fatal("sixth device changed session state")
			}
			if tc.name == "success" && (!strings.Contains(joined, "INSERT INTO dbo.tbl_account_session") || !strings.Contains(joined, "tbl_account_refresh_token")) {
				t.Fatal("session/token not created")
			}
			if tc.name == "wrong password" && !strings.Contains(joined, "FailedLoginAttempts") {
				t.Fatal("failed login not counted")
			}
		})
	}
}

func TestCreateLoginLocksAfterThirdWrongPasswordForOneHour(t *testing.T) {
	now := time.Date(2026, 12, 27, 1, 2, 3, 0, time.UTC)
	for prior, wantLock := range []bool{false, false, true} {
		state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "hash", int64(1), now, now, int64(prior), nil, int64(1), false}}}
		db := sql.OpenDB(criticalSessionConnector{state: state})
		repo, err := NewSessionRepository(db)
		if err != nil {
			t.Fatal(err)
		}
		session := domain.NewLoginSession{DeviceID: "device", SessionID: "session", Device: domain.LoginDevice{Identifier: "identifier"}, Tokens: domain.SessionTokenHashes{RefreshID: "refresh", AccessExpiresAt: now.Add(time.Minute), RefreshExpiresAt: now.Add(time.Hour)}}
		err = repo.CreateLogin(correlatedTestContext(), "synthetic", session, now, func(string, uint16) (bool, string, uint16, error) { return false, "", 0, nil })
		if !errors.Is(err, domain.ErrInvalidCredentials) || len(state.execArgs) == 0 {
			t.Fatalf("attempt %d: error=%v statements=%d", prior+1, err, len(state.execArgs))
		}
		args := state.execArgs[0]
		if got := args[0].Value; got != int64(prior+1) {
			t.Fatalf("attempt %d: persisted count=%v", prior+1, got)
		}
		lockValue := args[1].Value
		if wantLock {
			lockUntil, ok := lockValue.(time.Time)
			if !ok || !lockUntil.Equal(now.Add(time.Hour)) {
				t.Fatalf("third attempt lock-until=%v", lockValue)
			}
		} else if lockValue != nil {
			t.Fatalf("attempt %d unexpectedly locked: %v", prior+1, lockValue)
		}
		if closeErr := db.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
	}
}

func TestReadDevicesEnforcesOwnershipAndMemberStatus(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name    string
		member  int64
		revoked driver.Value
		expired bool
		target  string
		exists  int64
		want    error
		commit  bool
		execs   int
	}{
		{"list", 1, nil, false, "", 0, nil, true, 2},
		{"other account device", 1, nil, false, "foreign", 0, domain.ErrDeviceNotFound, true, 3},
		{"expired session", 1, nil, true, "", 0, domain.ErrSessionInvalid, true, 1},
		{"revoked session", 1, now, false, "", 0, domain.ErrSessionInvalid, true, 1},
		{"inactive member", 2, nil, false, "", 0, domain.ErrMemberInactive, true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := [][]driver.Value{{"synthetic", "device-id", "session-id", tc.revoked, tc.member, tc.expired}}
			if tc.target != "" {
				rows = append(rows, []driver.Value{tc.exists})
			} else if tc.name == "list" {
				rows = append(rows, nil)
			}
			state := &criticalSessionState{rows: rows}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewSessionRepository(db)
			_, _, err := repo.ReadDevices(correlatedTestContext(), [32]byte{}, tc.target, now)
			if !errors.Is(err, tc.want) || state.committed != tc.commit || len(state.execs) != tc.execs {
				t.Fatalf("error=%v committed=%v statements=%d", err, state.committed, len(state.execs))
			}
			if tc.name == "other account device" {
				assertOnlyAuditCommitted(t, state)
				if !state.rolledBack {
					t.Fatal("foreign device read retained activity updates")
				}
			}
			if tc.name == "other account device" && !strings.Contains(state.queries[1], "NIK=@p2") {
				t.Fatal("ownership check missing")
			}
		})
	}
}
