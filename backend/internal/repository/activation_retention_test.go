package repository

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestActivationCompletionUsesDurableVerifiedEmail(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name       string
		email      driver.Value
		verifiedAt driver.Value
		want       error
	}{
		{"verified evidence survives OTP cleanup", "synthetic@example.test", now, nil},
		{"missing evidence", nil, nil, ErrActivationPrerequisite},
		{"changed email", "other@example.test", now, ErrActivationPrerequisite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{
				{"synthetic", "synthetic@example.test", "InProgress", int64(1), nil, tc.email, tc.verifiedAt},
				{int64(0)},
			}}
			db := sql.OpenDB(criticalSessionConnector{state: state})
			t.Cleanup(func() { assertAuditCorrelation(t, state) })
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			repo, err := NewActivationRepository(db)
			if err != nil {
				t.Fatal(err)
			}
			err = repo.Complete(correlatedTestContext(), "activation", [32]byte{}, "synthetic-hash", 1, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("completion error: %v", err)
			}
			if tc.want == nil && (!state.committed || len(state.execs) != 3) {
				t.Fatal("completion did not commit")
			}
			if tc.want != nil {
				if !state.committed || len(state.execs) != 1 {
					t.Fatal("missing failure audit")
				}
				assertOnlyAuditCommitted(t, state)
			}
			for _, q := range state.queries {
				if strings.Contains(q, "tbl_account_otp") {
					t.Fatal("completion depends on retained OTP history")
				}
			}
		})
	}
}
