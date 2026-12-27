package repository

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

func TestVerifyOTPRepositoryTransitionsAndEmailBinding(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name         string
		issueEmail   driver.Value
		hash         []byte
		decision     domain.ActivationOTPDecision
		failSQL      bool
		wantVerified bool
		wantErr      bool
		wantCommit   bool
		execs        int
	}{
		{"verified", "synthetic@example.test", make([]byte, 32), domain.ActivationOTPDecision{Status: "Verified", VerifiedAt: &now, TerminalAt: &now}, false, true, false, true, 3},
		{"wrong email", "other@example.test", make([]byte, 32), domain.ActivationOTPDecision{}, false, false, false, true, 1},
		{"missing issue email", nil, make([]byte, 32), domain.ActivationOTPDecision{}, false, false, false, true, 1},
		{"bad digest", "synthetic@example.test", []byte{1}, domain.ActivationOTPDecision{}, false, false, true, true, 1},
		{"invalid transition", "synthetic@example.test", make([]byte, 32), domain.ActivationOTPDecision{Status: "Verified"}, false, false, true, true, 1},
		{"locked", "synthetic@example.test", make([]byte, 32), domain.ActivationOTPDecision{Status: "Locked", FailedAttempts: 3, TerminalAt: &now}, false, false, false, true, 3},
		{"database failure", "synthetic@example.test", make([]byte, 32), domain.ActivationOTPDecision{Status: "Verified", VerifiedAt: &now, TerminalAt: &now}, true, false, true, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{{"otp-id", tc.hash, int64(1), now.Add(time.Minute), int64(0), "synthetic", "synthetic@example.test", tc.issueEmail}}, failExec: tc.failSQL}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewActivationRepository(db)
			verified, err := repo.VerifyOTP(correlatedTestContext(), "activation", [32]byte{}, now, func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error) { return tc.decision, nil })
			if verified != tc.wantVerified || (err != nil) != tc.wantErr || state.committed != tc.wantCommit || len(state.execs) != tc.execs {
				t.Fatalf("verified=%v error=%v committed=%v statements=%d", verified, err, state.committed, len(state.execs))
			}
			if !tc.wantCommit && !state.rolledBack {
				t.Fatal("transaction did not roll back")
			}
			if tc.execs == 1 && tc.wantCommit {
				assertOnlyAuditCommitted(t, state)
			}
			if tc.wantVerified && (!strings.Contains(state.execs[1], "VerifiedEmail") || !strings.Contains(state.execs[2], "tbl_auth_audit_log")) {
				t.Fatal("verified evidence and audit were not stored atomically")
			}
		})
	}
}

func TestVerifyOTPCallbackFailureAuditsWithoutChangingOTP(t *testing.T) {
	now := time.Now()
	state := &criticalSessionState{rows: [][]driver.Value{{"otp", make([]byte, 32), int64(1), now, int64(0), "synthetic", "s@example.test", "s@example.test"}}}
	db := sql.OpenDB(criticalSessionConnector{state: state})
	t.Cleanup(func() { assertAuditCorrelation(t, state) })
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	repo, _ := NewActivationRepository(db)
	sentinel := errors.New("synthetic callback failure")
	_, err := repo.VerifyOTP(correlatedTestContext(), "activation", [32]byte{}, now, func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error) {
		return domain.ActivationOTPDecision{}, sentinel
	})
	if !errors.Is(err, sentinel) || !state.committed || len(state.execs) != 1 {
		t.Fatal("callback failure not audited")
	}
	assertOnlyAuditCommitted(t, state)
}

func TestIssueOTPTransactionPreservesStateOnDeliveryFailure(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name       string
		sendErr    bool
		sqlErr     bool
		wantCommit bool
		statements int
	}{
		{"sent", false, false, true, 4}, {"provider failure", true, false, true, 1}, {"database failure", false, true, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "s@example.test", nil, nil, "Ready", nil, int64(0), nil}, {int64(0)}}, failExec: tc.sqlErr}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, _ := NewActivationRepository(db)
			err := repo.IssueOTP(correlatedTestContext(), "activation", [32]byte{}, now, func(s domain.ActivationIssueState) (domain.ActivationIssue, error) {
				if s.Email != "s@example.test" || s.Status != "Ready" {
					t.Error("incorrect locked prerequisites")
				}
				if tc.sendErr {
					return domain.ActivationIssue{}, errors.New("synthetic provider failure")
				}
				return domain.ActivationIssue{ID: "synthetic-otp", KeyVersion: 1, SentAt: now}, nil
			})
			if (err != nil) != (tc.sendErr || tc.sqlErr) || state.committed != tc.wantCommit || len(state.execs) != tc.statements {
				t.Fatalf("error=%v committed=%v statements=%d", err, state.committed, len(state.execs))
			}
			if !tc.wantCommit && !state.rolledBack {
				t.Fatal("failed issuance did not roll back")
			}
			if tc.sendErr {
				assertOnlyAuditCommitted(t, state)
			}
			if tc.wantCommit && !tc.sendErr && (!strings.Contains(state.execs[0], "Invalidated") || !strings.Contains(state.execs[2], "VerifiedEmail = NULL")) {
				t.Fatal("replacement did not invalidate prior OTP and proof")
			}
		})
	}
}
