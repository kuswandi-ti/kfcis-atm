package repository

import (
	"context"
	"database/sql/driver"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

const auditTestRequestID = "721b5492-98d1-4d85-bd96-8c7e813c9082"

func TestResetRequestAuditsEligibilityWithoutInventingDelivery(t *testing.T) {
	now := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	active := []driver.Value{"synthetic", "s@example.test", int64(1), now, "hash"}
	for _, tc := range []struct {
		name     string
		accounts [][]driver.Value
		eligible bool
	}{
		{"active", [][]driver.Value{active}, true},
		{"unknown", nil, false},
		{"duplicate", [][]driver.Value{active, {"other", "s@example.test", int64(1), now, "hash"}}, false},
		{"inactive", [][]driver.Value{{"synthetic", "s@example.test", int64(2), now, "hash"}}, false},
		{"not activated", [][]driver.Value{{"synthetic", "s@example.test", int64(1), nil, nil}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{queryResults: [][][]driver.Value{{{now.Add(-time.Minute)}}, {{int64(1)}}, tc.accounts}}
			var mirror []domain.AuthenticationAuditEvent
			repo, _ := NewPasswordManagementRepository(openCriticalFixture(t, state), auditCapture(state, &mirror))
			delivery, err := repo.IssuePasswordReset(correlatedTestContext(), "s@example.test", "reset", [32]byte{1}, now)
			if err != nil || (delivery != nil) != tc.eligible || len(mirror) != 1 || mirror[0].Type != "PasswordResetRequested" || !reflect.DeepEqual(mirror, state.persistedAudits) {
				t.Fatal("reset eligibility, request audit, or commit result lost")
			}
			var requestArgs []driver.NamedValue
			for i, query := range state.execs {
				if strings.Contains(query, "INSERT INTO dbo.tbl_account_password_reset") {
					requestArgs = state.execArgs[i]
				}
			}
			if len(requestArgs) != 8 {
				t.Fatal("reset request not recorded")
			}
			if tc.eligible {
				if delivery.Email != "s@example.test" || requestArgs[1].Value != "synthetic" || requestArgs[4].Value == nil || requestArgs[7].Value != "Pending" {
					t.Fatal("eligible reset lost delivery state")
				}
			} else {
				token, ok := requestArgs[4].Value.([]byte)
				if requestArgs[1].Value != nil || !ok || token != nil || requestArgs[6].Value != nil || requestArgs[7].Value != "NotApplicable" {
					t.Fatal("ineligible reset created identity, token, or delivery")
				}
			}
		})
	}
}

func TestResetRequestStorageFailuresDoNotPublishSuccessfulAudit(t *testing.T) {
	now := time.Now().UTC()
	for _, failure := range []string{"window", "count", "account", "supersede", "insert", "audit", "commit"} {
		t.Run(failure, func(t *testing.T) {
			state := &criticalSessionState{queryResults: [][][]driver.Value{{{now}}, {{int64(1)}}, {{"synthetic", "s@example.test", int64(1), now, "hash"}}}}
			switch failure {
			case "window":
				state.queryFailureAt = 1
			case "count":
				state.queryFailureAt = 2
			case "account":
				state.queryFailureAt = 3
			case "supersede":
				state.failAt = 1
			case "insert":
				state.failAt = 2
			case "audit":
				state.failAt = 3
			case "commit":
				state.commitErr = errors.New("synthetic commit failure")
			}
			var mirror []domain.AuthenticationAuditEvent
			repo, _ := NewPasswordManagementRepository(openCriticalFixture(t, state), auditCapture(state, &mirror))
			delivery, err := repo.IssuePasswordReset(correlatedTestContext(), "s@example.test", "reset", [32]byte{}, now)
			if err == nil || delivery != nil || state.committed || len(mirror) != 0 || len(state.persistedAudits) != 0 {
				t.Fatal("failed reset request reported successful delivery or audit")
			}
		})
	}
}

func TestResetRecoveryReadsPreserveFailuresAndCurrentStatus(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		name               string
		row                []driver.Value
		want               string
		invalid, technical bool
	}{
		{"pending", []driver.Value{"Issued", now.Add(time.Minute)}, "pending", false, false},
		{"expired", []driver.Value{"Issued", now}, "expired", false, false},
		{"no expiry", []driver.Value{"Issued", nil}, "expired", false, false},
		{"completed", []driver.Value{"Completed", now.Add(-time.Minute)}, "completed", false, false},
		{"superseded", []driver.Value{"Superseded", now.Add(time.Minute)}, "superseded", false, false},
		{"unknown", nil, "", true, false},
		{"database failure", nil, "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &criticalSessionState{rows: [][]driver.Value{tc.row}}
			if tc.technical {
				state.queryFailureAt = 1
			}
			repo, _ := NewPasswordManagementRepository(openCriticalFixture(t, state))
			status, err := repo.PasswordResetStatus(correlatedTestContext(), "reset", [32]byte{}, now)
			if tc.technical {
				if err == nil || errors.Is(err, domain.ErrPasswordResetTokenInvalid) || status.Status != "" {
					t.Fatal("database failure became a business status")
				}
			} else {
				var wantErr error
				if tc.invalid {
					wantErr = domain.ErrPasswordResetTokenInvalid
				}
				if !errors.Is(err, wantErr) || status.Status != tc.want {
					t.Fatal("recovery status changed")
				}
			}
			if len(state.execs) != 0 {
				t.Fatal("status read wrote state or audit")
			}
		})
	}
	for _, tc := range []struct {
		row          []driver.Value
		queryFailure bool
		want         error
	}{
		{[]driver.Value{true}, false, nil}, {[]driver.Value{false}, false, domain.ErrPasswordResetTokenInvalid}, {nil, false, domain.ErrPasswordResetTokenInvalid}, {nil, true, nil},
	} {
		state := &criticalSessionState{rows: [][]driver.Value{tc.row}}
		if tc.queryFailure {
			state.queryFailureAt = 1
		}
		repo, _ := NewPasswordManagementRepository(openCriticalFixture(t, state))
		err := repo.ValidatePasswordReset(correlatedTestContext(), [32]byte{}, now)
		if tc.queryFailure {
			if err == nil || errors.Is(err, domain.ErrPasswordResetTokenInvalid) {
				t.Fatal("validation database error hidden")
			}
		} else if !errors.Is(err, tc.want) {
			t.Fatal("reset validity changed")
		}
	}
}

func auditFixtureRows(id int64, eventType, outcome string, category, requestID driver.Value) *fixtureRows {
	return &fixtureRows{columns: []string{"AuditEventID", "OccurredAt", "EventType", "Outcome", "FailureCategory", "RequestID"},
		values: [][]driver.Value{{id, time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), eventType, outcome, category, requestID}}}
}

func correlatedTestContext() context.Context {
	return domain.WithRequestID(context.Background(), auditTestRequestID)
}

func assertAuditCorrelation(t *testing.T, state *criticalSessionState) {
	t.Helper()
	for i, query := range state.execs {
		if !strings.Contains(query, "INSERT INTO dbo.tbl_auth_audit_log") {
			continue
		}
		args := state.execArgs[i]
		if !strings.Contains(query, "RequestID") || len(args) == 0 || args[len(args)-1].Value != auditTestRequestID {
			t.Error("audit did not receive the request correlation as a SQL parameter")
		}
		if strings.Contains(query, auditTestRequestID) {
			t.Error("request ID concatenated into SQL")
		}
	}
}

func TestRateLimitAuditCorrelationAndFailure(t *testing.T) {
	for _, fail := range []bool{false, true} {
		state := &criticalSessionState{failExec: fail}
		audit, err := NewAuthenticationAudit(openCriticalFixture(t, state))
		if err != nil {
			t.Fatal(err)
		}
		err = audit.RecordRateLimitRejection(correlatedTestContext())
		if (err != nil) != fail {
			t.Fatalf("audit failure hidden: %v", err)
		}
		if len(state.execs) != 1 {
			t.Fatal("expected one audit insert")
		}
		assertAuditCorrelation(t, state)
	}
	if _, err := NewAuthenticationAudit(nil); err == nil {
		t.Fatal("nil database accepted")
	}
	var unavailable *AuthenticationAudit
	if unavailable.RecordRateLimitRejection(context.Background()) == nil {
		t.Fatal("unavailable audit accepted")
	}
}

func TestAuditWithoutHTTPRequestUsesNullParameter(t *testing.T) {
	state := &criticalSessionState{}
	audit, err := NewAuthenticationAudit(openCriticalFixture(t, state))
	if err != nil {
		t.Fatal(err)
	}
	if err = audit.RecordRateLimitRejection(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(state.execArgs) != 1 || state.execArgs[0][6].Value != "" || !strings.Contains(state.execs[0], "NULLIF(@p7,'')") {
		t.Fatal("background audit fabricated a request correlation")
	}
}

func assertOnlyAuditCommitted(t *testing.T, state *criticalSessionState) {
	t.Helper()
	if len(state.committedStatements) == 0 {
		t.Fatal("expected a persisted rejection audit")
	}
	for _, query := range state.committedStatements {
		if !strings.HasPrefix(query, "INSERT INTO dbo.tbl_auth_audit_log") {
			t.Fatal("rejection committed a business-state mutation")
		}
	}
}

func auditCapture(state *criticalSessionState, output *[]domain.AuthenticationAuditEvent) domain.AuthenticationAuditSink {
	return func(_ context.Context, event domain.AuthenticationAuditEvent) {
		if !state.committed {
			panic("audit mirror ran before commit")
		}
		*output = append(*output, event)
	}
}

func TestAuditMirrorRequiresSuccessfulCommit(t *testing.T) {
	for _, mode := range []string{"commit", "rollback", "commit failure", "write failure", "invalid metadata"} {
		t.Run(mode, func(t *testing.T) {
			state := &criticalSessionState{}
			if mode == "commit failure" {
				state.commitErr = errors.New("synthetic commit failure")
			}
			if mode == "write failure" {
				state.failExec = true
			}
			if mode == "invalid metadata" {
				state.auditOverride = [][]driver.Value{{int64(0), time.Now(), "Login", "Success", nil, nil}}
			}
			var mirrored []domain.AuthenticationAuditEvent
			tx, err := beginAuditTx(correlatedTestContext(), openCriticalFixture(t, state), nil, auditCapture(state, &mirrored))
			if err != nil {
				t.Fatal(err)
			}
			id, writeErr := tx.RecordAudit(correlatedTestContext(), auditRecord{Type: "Login", NIK: "private-member", DeviceID: "private-device", SessionID: "private-session", Outcome: "Success"})
			if len(mirrored) != 0 {
				t.Fatal("uncommitted event published")
			}
			if mode == "write failure" || mode == "invalid metadata" {
				if writeErr == nil {
					t.Fatal("audit failure hidden")
				}
				_ = tx.Rollback()
			} else {
				if writeErr != nil || id <= 0 {
					t.Fatal("audit insert did not return its identity")
				}
				if mode == "rollback" {
					_ = tx.Rollback()
				} else {
					err = tx.Commit()
					if (err != nil) != (mode == "commit failure") {
						t.Fatal("commit failure hidden")
					}
				}
			}
			want := 0
			if mode == "commit" {
				want = 1
			}
			if len(mirrored) != want || len(state.persistedAudits) != want || !reflect.DeepEqual(mirrored, state.persistedAudits) {
				t.Fatal("JSON mirror differs from committed SQL audit")
			}
			for _, q := range state.execs {
				if strings.Contains(q, "private-") {
					t.Fatal("audit parameter interpolated into SQL")
				}
			}
		})
	}
}

func TestAuditSavepointDiscardsOnlyRolledBackEvents(t *testing.T) {
	state := &criticalSessionState{}
	var mirrored []domain.AuthenticationAuditEvent
	ctx := correlatedTestContext()
	tx, err := beginAuditTx(ctx, openCriticalFixture(t, state), nil, auditCapture(state, &mirrored))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.RecordAudit(ctx, auditRecord{Type: "ActivationStart", Outcome: "Success"}); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, `SAVE TRANSACTION before_device_changes`); err != nil {
		t.Fatal(err)
	}
	checkpoint := len(tx.pending)
	if _, err = tx.RecordAudit(ctx, auditRecord{Type: "DeviceRegistered", Outcome: "Success"}); err != nil {
		t.Fatal(err)
	}
	if err = tx.RestoreSavepoint(ctx, `ROLLBACK TRANSACTION before_device_changes`, checkpoint); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.RecordAudit(ctx, auditRecord{Type: "Login", Outcome: "Failed", FailureCategory: "DeviceLimit"}); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if len(mirrored) != 2 || mirrored[0].ID != 1 || mirrored[1].ID != 3 || !reflect.DeepEqual(mirrored, state.persistedAudits) {
		t.Fatal("savepoint rollback published canceled audit rows")
	}
}

func TestDeviceLimitDoesNotMirrorRolledBackExpiry(t *testing.T) {
	now := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "hash", int64(1), now, now, int64(0), nil, int64(1), false}, nil, {int64(5)}}, revocations: [][][]driver.Value{{{"synthetic", "expired-device", "expired-session"}}, nil}}
	var mirrored []domain.AuthenticationAuditEvent
	repo, _ := NewSessionRepository(openCriticalFixture(t, state), auditCapture(state, &mirrored))
	err := repo.CreateLogin(correlatedTestContext(), "synthetic", domain.NewLoginSession{DeviceID: "new-device", SessionID: "new-session", Device: domain.LoginDevice{Identifier: "identifier"}, Tokens: domain.SessionTokenHashes{RefreshID: "refresh", AccessExpiresAt: now.Add(time.Minute), RefreshExpiresAt: now.Add(time.Hour)}}, now, func(string, uint16) (bool, string, uint16, error) { return true, "", 0, nil })
	if !errors.Is(err, domain.ErrDeviceLimit) || len(mirrored) != 1 || mirrored[0].Type != "Login" || mirrored[0].FailureCategory != "DeviceLimit" || !reflect.DeepEqual(mirrored, state.persistedAudits) {
		t.Fatal("device rejection retained canceled expiry/device/session events")
	}
	for _, query := range state.committedStatements {
		if strings.Contains(query, "RevokedAt=") || strings.Contains(query, "INSERT INTO dbo.tbl_account_device") {
			t.Fatal("savepoint rejection retained device/session state changes")
		}
	}
}

func TestNewDeviceAndSessionCreationHaveDistinctCommittedEvents(t *testing.T) {
	now := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "hash", int64(1), now, now, int64(0), nil, int64(1), false}, nil, {int64(0)}}, revocations: [][][]driver.Value{{{"synthetic", "expired-device", "expired-session"}}, nil}}
	var mirrored []domain.AuthenticationAuditEvent
	repo, _ := NewSessionRepository(openCriticalFixture(t, state), auditCapture(state, &mirrored))
	err := repo.CreateLogin(correlatedTestContext(), "synthetic", domain.NewLoginSession{DeviceID: "new-device", SessionID: "new-session", Device: domain.LoginDevice{Identifier: "identifier"}, Tokens: domain.SessionTokenHashes{RefreshID: "refresh", AccessExpiresAt: now.Add(time.Minute), RefreshExpiresAt: now.Add(time.Hour)}}, now, func(string, uint16) (bool, string, uint16, error) { return true, "", 0, nil })
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, event := range mirrored {
		types = append(types, event.Type)
	}
	if !reflect.DeepEqual(types, []string{"SessionExpired", "DeviceRegistered", "SessionCreated", "Login"}) || !reflect.DeepEqual(mirrored, state.persistedAudits) {
		t.Fatal("creation/expiry audit coverage incomplete")
	}
}

func TestSessionRevocationAuditsAffectedTargets(t *testing.T) {
	now := time.Now().UTC()
	state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "actor-session", "actor-device", nil, int64(1), false}}, revocations: [][][]driver.Value{{{"synthetic", "target-device-1", "target-session-1"}, {"synthetic", "target-device-2", "target-session-2"}}}}
	var mirrored []domain.AuthenticationAuditEvent
	repo, _ := NewSessionRepository(openCriticalFixture(t, state), auditCapture(state, &mirrored))
	if err := repo.LogoutDevices(correlatedTestContext(), [32]byte{}, "", true, now); err != nil {
		t.Fatal(err)
	}
	var targets []string
	for i, query := range state.execs {
		if strings.Contains(query, "INSERT INTO dbo.tbl_auth_audit_log") && state.execArgs[i][0].Value == "SessionRevoked" {
			targets = append(targets, state.execArgs[i][3].Value.(string))
		}
	}
	if !reflect.DeepEqual(targets, []string{"target-session-1", "target-session-2"}) || len(mirrored) != 3 || !reflect.DeepEqual(mirrored, state.persistedAudits) {
		t.Fatal("revocation audit lost target identities or claimed caller revocation")
	}
}

func TestOTPProviderFailurePersistsRejectionWithoutChangingOTPState(t *testing.T) {
	for _, failAudit := range []bool{false, true} {
		now := time.Now().UTC()
		state := &criticalSessionState{rows: [][]driver.Value{{"synthetic", "s@example.test", nil, nil, "Ready", nil, int64(0), nil}, {int64(0)}}, failExec: failAudit}
		var mirrored []domain.AuthenticationAuditEvent
		repo, _ := NewActivationRepository(openCriticalFixture(t, state), auditCapture(state, &mirrored))
		providerErr := errors.New("private-provider-detail")
		err := repo.IssueOTP(correlatedTestContext(), "activation", [32]byte{}, now, func(domain.ActivationIssueState) (domain.ActivationIssue, error) {
			return domain.ActivationIssue{}, &domain.AuthenticationAuditFailure{Cause: providerErr, Category: "EmailDelivery"}
		})
		if failAudit {
			if err == nil || errors.Is(err, providerErr) || state.committed || len(mirrored) != 0 {
				t.Fatal("failed audit was reported as an audited provider rejection")
			}
		} else {
			if !errors.Is(err, providerErr) || len(mirrored) != 1 || mirrored[0].Type != "OTPIssued" || mirrored[0].Outcome != "Failed" || mirrored[0].FailureCategory != "EmailDelivery" {
				t.Fatal("provider failure not audited")
			}
			assertOnlyAuditCommitted(t, state)
		}
	}
}

func TestPasswordDeliveryStatusAndAuditAreAtomic(t *testing.T) {
	for _, failure := range []string{"none", "begin", "update", "audit", "commit", "missing subject"} {
		t.Run(failure, func(t *testing.T) {
			subject := "private-member"
			state := &criticalSessionState{deliverySubject: &subject}
			switch failure {
			case "begin":
				state.beginErr = errors.New("synthetic begin failure")
			case "update":
				state.failAt = 1
			case "audit":
				state.failAt = 2
			case "commit":
				state.commitErr = errors.New("synthetic commit failure")
			case "missing subject":
				state.deliverySubject = nil
			}
			var mirrored []domain.AuthenticationAuditEvent
			repo, _ := NewPasswordManagementRepository(openCriticalFixture(t, state), auditCapture(state, &mirrored))
			err := repo.RecordPasswordResetDelivery(correlatedTestContext(), "reset-id", true)
			if failure == "none" {
				if err != nil || !state.committed || len(mirrored) != 1 || mirrored[0].Type != "PasswordResetEmailAccepted" || !reflect.DeepEqual(mirrored, state.persistedAudits) || state.execArgs[1][1].Value != subject {
					t.Fatal("delivery state and subject-bound audit did not commit together")
				}
			} else if err == nil || state.committed || len(state.committedStatements) != 0 || len(mirrored) != 0 {
				t.Fatal("delivery failure left a committed state/mirror")
			}
		})
	}
}

func TestPasswordFailureAuditsDoNotChangeCredentials(t *testing.T) {
	now := time.Now().UTC()
	for _, flow := range []string{"wrong current password", "invalid reset token", "reset rate limit"} {
		state := &criticalSessionState{}
		var mirrored []domain.AuthenticationAuditEvent
		db := openCriticalFixture(t, state)
		repo, _ := NewPasswordManagementRepository(db, auditCapture(state, &mirrored))
		var err, want error
		switch flow {
		case "wrong current password":
			state.rows = [][]driver.Value{{"synthetic", "actor-session", nil, now.Add(time.Minute), now.Add(time.Hour), "s@example.test", "private-hash", int64(1), int64(1)}}
			_, err = repo.ChangePassword(correlatedTestContext(), [32]byte{}, []byte("private-password"), []byte("private-new-password"), now, func([]byte, string, uint16) (bool, error) { return false, nil }, func([]byte) (string, uint16, error) {
				t.Fatal("rejected change hashed a new password")
				return "", 0, nil
			})
			want = domain.ErrPasswordCurrentInvalid
		case "invalid reset token":
			state.rows = [][]driver.Value{nil}
			err = repo.CompletePasswordReset(correlatedTestContext(), [32]byte{}, []byte("private-new-password"), now, func([]byte) (string, uint16, error) { t.Fatal("invalid reset hashed a password"); return "", 0, nil })
			want = domain.ErrPasswordResetTokenInvalid
		case "reset rate limit":
			state.rows = [][]driver.Value{{now}, {int64(3)}}
			_, err = repo.IssuePasswordReset(correlatedTestContext(), "s@example.test", "reset-id", [32]byte{}, now)
			want = domain.ErrPasswordResetRateLimited
		}
		if !errors.Is(err, want) || len(mirrored) != 1 || mirrored[0].Outcome != "Failed" || !reflect.DeepEqual(mirrored, state.persistedAudits) {
			t.Fatal("password rejection audit or original result lost")
		}
		assertOnlyAuditCommitted(t, state)
	}
}

func TestPasswordChangeNotificationFailureAuditUsesCommittedMetadata(t *testing.T) {
	state := &criticalSessionState{}
	var mirrored []domain.AuthenticationAuditEvent
	repo, _ := NewPasswordManagementRepository(openCriticalFixture(t, state), auditCapture(state, &mirrored))
	if err := repo.RecordPasswordChangeEmailFailure(correlatedTestContext(), [32]byte{}); err != nil {
		t.Fatal(err)
	}
	if len(mirrored) != 1 || mirrored[0].Type != "PasswordChangeEmailFailed" || !reflect.DeepEqual(mirrored, state.persistedAudits) {
		t.Fatal("notification audit was not mirrored after commit")
	}
}

func TestAuditProjectionAndRevocationReadFailuresRemainErrors(t *testing.T) {
	for _, mode := range []string{"bad scan", "row iteration", "revocation scan", "revocation iteration"} {
		state := &criticalSessionState{}
		var mirrored []domain.AuthenticationAuditEvent
		tx, err := beginAuditTx(correlatedTestContext(), openCriticalFixture(t, state), nil, auditCapture(state, &mirrored))
		if err != nil {
			t.Fatal(err)
		}
		sentinel := errors.New("private-iteration-diagnostic")
		switch mode {
		case "bad scan":
			state.auditOverride = [][]driver.Value{{"not-an-id", time.Now(), "Login", "Success", nil, nil}}
			_, err = tx.RecordAudit(correlatedTestContext(), auditRecord{Type: "Login", Outcome: "Success"})
		case "row iteration":
			state.auditOverride = [][]driver.Value{}
			state.auditIterationErr = sentinel
			err = tx.CollectAuditRows(correlatedTestContext(), insertAuditSQL, "Login", "", "", "", "Success", "", auditTestRequestID)
		case "revocation scan":
			state.revocations = [][][]driver.Value{{{nil, "device", "session"}}}
			err = tx.RevokeSessions(correlatedTestContext(), "SessionRevoked", `UPDATE dbo.tbl_account_session SET RevokedAt=@p1 OUTPUT INSERTED.NIK,INSERTED.DeviceID,INSERTED.SessionID WHERE NIK=@p2`, time.Now(), "synthetic")
		case "revocation iteration":
			state.revocationIterationErr = sentinel
			err = tx.RevokeSessions(correlatedTestContext(), "SessionRevoked", `UPDATE dbo.tbl_account_session SET RevokedAt=@p1 OUTPUT INSERTED.NIK,INSERTED.DeviceID,INSERTED.SessionID WHERE NIK=@p2`, time.Now(), "synthetic")
		}
		if err == nil {
			t.Fatal("SQL read/iteration failure became success")
		}
		if strings.Contains(mode, "iteration") && !errors.Is(err, sentinel) {
			t.Fatal("iteration cause lost")
		}
		_ = tx.Rollback()
		if len(mirrored) != 0 || state.committed {
			t.Fatal("failed audit/revocation read was published")
		}
	}
}

func TestAuditInputValidationDoesNotWriteAndCheckpointValidationDoesNotExecute(t *testing.T) {
	state := &criticalSessionState{}
	tx, err := beginAuditTx(correlatedTestContext(), openCriticalFixture(t, state), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.RecordAudit(correlatedTestContext(), auditRecord{Type: "private-secret", Outcome: "Success"}); err == nil || len(state.execs) != 0 {
		t.Fatal("unsafe label reached SQL")
	}
	if err = tx.RestoreSavepoint(correlatedTestContext(), "not SQL", 1); err == nil || len(state.execs) != 0 {
		t.Fatal("invalid checkpoint executed SQL")
	}
	_ = tx.Rollback()
}
