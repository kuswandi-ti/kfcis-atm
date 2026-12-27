package repository

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

func TestAuthenticationTransactionFailuresRemainErrors(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	ctx := correlatedTestContext()
	for _, tc := range []struct {
		name   string
		rows   [][]driver.Value
		writes int
		run    func(*sql.DB) error
	}{
		{"complete", [][]driver.Value{{"synthetic", "s@example.test", "InProgress", int64(1), nil, "s@example.test", now}, {int64(0)}}, 3, func(db *sql.DB) error {
			r, _ := NewActivationRepository(db)
			return r.Complete(ctx, "activation", [32]byte{}, "synthetic-hash", 1, now)
		}},
		{"issue", [][]driver.Value{{"synthetic", "s@example.test", nil, nil, "Ready", nil, int64(0), nil}, {int64(0)}}, 4, func(db *sql.DB) error {
			r, _ := NewActivationRepository(db)
			return r.IssueOTP(ctx, "activation", [32]byte{}, now, func(domain.ActivationIssueState) (domain.ActivationIssue, error) {
				return domain.ActivationIssue{ID: "otp", KeyVersion: 1, SentAt: now}, nil
			})
		}},
		{"verify", [][]driver.Value{{"otp", make([]byte, 32), int64(1), now.Add(time.Minute), int64(0), "synthetic", "s@example.test", "s@example.test"}}, 3, func(db *sql.DB) error {
			r, _ := NewActivationRepository(db)
			_, err := r.VerifyOTP(ctx, "activation", [32]byte{}, now, func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error) {
				return domain.ActivationOTPDecision{Status: "Verified", VerifiedAt: &now, TerminalAt: &now}, nil
			})
			return err
		}},
		{"start", [][]driver.Value{{"synthetic", nil, nil, nil, int64(1)}, nil}, 2, func(db *sql.DB) error {
			r, _ := NewActivationRepository(db)
			_, err := r.StartOrRotate(ctx, "synthetic", "activation", [32]byte{}, now, now.Add(5*time.Minute), func(string, uint16) (bool, error) { return true, nil })
			return err
		}},
		{"logout", [][]driver.Value{{"session", "synthetic", nil, false}}, 3, func(db *sql.DB) error { r, _ := NewSessionRepository(db); return r.LogoutCurrent(ctx, [32]byte{}, now) }},
		{"refresh", [][]driver.Value{{"token", "session", "synthetic", nil, nil, nil, int64(1), false}}, 4, func(db *sql.DB) error {
			r, _ := NewSessionRepository(db)
			return r.RotateRefresh(ctx, [32]byte{}, domain.SessionTokenHashes{RefreshID: "next", AccessExpiresAt: now.Add(time.Minute), RefreshExpiresAt: now.Add(time.Hour)}, now)
		}},
		{"validate", [][]driver.Value{{"synthetic", "session", "device", now.Add(time.Minute), nil, int64(1), false}}, 2, func(db *sql.DB) error {
			r, _ := NewSessionRepository(db)
			_, err := r.ValidateAccess(ctx, [32]byte{}, now)
			return err
		}},
		{"password reset", [][]driver.Value{{"reset", "synthetic", "Issued", nil, now.Add(time.Minute), int64(1), now}}, 5, func(db *sql.DB) error {
			r, _ := NewPasswordManagementRepository(db)
			return r.CompletePasswordReset(ctx, [32]byte{}, []byte("new"), now, func([]byte) (string, uint16, error) { return "new-hash", 1, nil })
		}},
		{"password change", [][]driver.Value{{"synthetic", "session", nil, now.Add(time.Minute), now.Add(time.Hour), "s@example.test", "old-hash", int64(1), int64(1)}}, 4, func(db *sql.DB) error {
			r, _ := NewPasswordManagementRepository(db)
			_, err := r.ChangePassword(ctx, [32]byte{}, []byte("old"), []byte("new"), now, func(secret []byte, _ string, _ uint16) (bool, error) { return string(secret) == "old", nil }, func([]byte) (string, uint16, error) { return "new-hash", 1, nil })
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for stage := -2; stage <= tc.writes; stage++ {
				t.Run(fmt.Sprint(stage), func(t *testing.T) {
					state := &criticalSessionState{rows: append([][]driver.Value(nil), tc.rows...)}
					sentinel := errors.New("synthetic transaction failure")
					switch stage {
					case -2:
						state.beginErr = sentinel
					case -1:
						state.commitErr = sentinel
					default:
						state.failAt = stage
					}
					err := tc.run(openCriticalFixture(t, state))
					if stage == 0 {
						if err != nil || !state.committed || len(state.execs) != tc.writes {
							t.Fatalf("successful path: %v writes=%d", err, len(state.execs))
						}
					} else {
						if err == nil || state.committed {
							t.Fatal("transaction failure reported as success")
						}
						if stage > 0 && (!state.rolledBack || len(state.execs) != stage) {
							t.Fatal("SQL failure did not stop and roll back transaction")
						}
						if stage < 0 && !errors.Is(err, sentinel) {
							t.Fatal("underlying transaction error lost")
						}
					}
					assertAuditCorrelation(t, state)
				})
			}
		})
	}
}
