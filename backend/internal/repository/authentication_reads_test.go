package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"
)

func openCriticalFixture(t *testing.T, state *criticalSessionState) *sql.DB {
	t.Helper()
	db := sql.OpenDB(criticalSessionConnector{state: state})
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}

func TestActivationStatusStoredStateAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		rows    [][]driver.Value
		want    string
		invalid bool
	}{
		{"ready", [][]driver.Value{{"Ready"}}, "Ready", false},
		{"progress", [][]driver.Value{{"InProgress"}}, "InProgress", false},
		{"activated", [][]driver.Value{{"Activated"}}, "Activated", false},
		{"unknown state", [][]driver.Value{{"Unexpected"}}, "", true},
		{"not found", [][]driver.Value{nil}, "", true},
		{"database failure", nil, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: tc.rows}
			repo, err := NewActivationRepository(openCriticalFixture(t, state))
			if err != nil {
				t.Fatal(err)
			}
			got, err := repo.Status(context.Background(), "synthetic", [32]byte{}, time.Now())
			if (err != nil) != tc.invalid || got != tc.want {
				t.Fatalf("status=%q error=%v", got, err)
			}
			if tc.name == "not found" && !errors.Is(err, ErrActivationCredentialInvalid) {
				t.Fatal("missing credential not rejected")
			}
			if len(state.execs) != 0 {
				t.Fatal("status read wrote data")
			}
		})
	}
}

func TestRateLimitSessionResolution(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		for _, tc := range []struct {
			name string
			rows [][]driver.Value
			want string
			fail bool
		}{
			{"found", [][]driver.Value{{"ABC"}}, "abc", false},
			{"missing", [][]driver.Value{nil}, "", false},
			{"database failure", nil, "", true},
		} {
			t.Run(tc.name+map[bool]string{true: "/refresh", false: "/access"}[refresh], func(t *testing.T) {
				state := &criticalSessionState{rows: tc.rows}
				repo, err := NewSessionRepository(openCriticalFixture(t, state))
				if err != nil {
					t.Fatal(err)
				}
				got, err := repo.RateLimitSessionID(context.Background(), [32]byte{}, refresh)
				if (err != nil) != tc.fail || got != tc.want {
					t.Fatalf("id=%q error=%v", got, err)
				}
				if len(state.queries) != 1 || strings.Contains(state.queries[0], "tbl_account_refresh_token") != refresh || len(state.execs) != 0 {
					t.Fatal("wrong token source or unexpected write")
				}
			})
		}
	}
}

func TestServiceHoursRepositoryReadAndFailure(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rows  [][]driver.Value
		count int
		fail  bool
	}{
		{"schedule", [][]driver.Value{{int64(1), int64(28800), int64(61200)}}, 1, false},
		{"empty", [][]driver.Value{nil}, 0, false},
		{"database failure", nil, 0, true},
		{"invalid row", [][]driver.Value{{"invalid", int64(0), int64(0)}}, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: tc.rows}
			repo, err := NewServiceHoursRepository(openCriticalFixture(t, state))
			if err != nil {
				t.Fatal(err)
			}
			got, err := repo.ReadSchedule(context.Background())
			if (err != nil) != tc.fail || len(got) != tc.count {
				t.Fatalf("count=%d error=%v", len(got), err)
			}
			if len(got) > 0 && (got[0].Day != 1 || got[0].OpenSeconds != 28800 || got[0].CloseSeconds != 61200) {
				t.Fatal("schedule changed")
			}
			if len(state.execs) != 0 {
				t.Fatal("schedule read wrote data")
			}
		})
	}
}
