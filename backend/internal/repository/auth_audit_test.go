package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

const auditTestRequestID = "721b5492-98d1-4d85-bd96-8c7e813c9082"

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
	if len(state.execArgs) != 1 || state.execArgs[0][3].Value != "" || !strings.Contains(state.execs[0], "NULLIF(@p4,'')") {
		t.Fatal("background audit fabricated a request correlation")
	}
}
