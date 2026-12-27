package domain

import (
	"errors"
	"testing"
	"time"
)

func TestAuditMetadataRejectsArbitraryLabelsAndCorrelation(t *testing.T) {
	valid := AuthenticationAuditEvent{ID: 1, OccurredAt: time.Now().UTC(), Type: "Login", Outcome: "Success", RequestID: "721b5492-98d1-4d85-bd96-8c7e813c9082"}
	if !ValidAuthenticationAuditMetadata(valid) {
		t.Fatal("valid SQL metadata rejected")
	}
	for _, change := range []func(*AuthenticationAuditEvent){
		func(e *AuthenticationAuditEvent) { e.ID = 0 }, func(e *AuthenticationAuditEvent) { e.OccurredAt = time.Time{} },
		func(e *AuthenticationAuditEvent) { e.Type = "private-password" }, func(e *AuthenticationAuditEvent) { e.Outcome = "private-token" },
		func(e *AuthenticationAuditEvent) { e.FailureCategory = "private-credential" }, func(e *AuthenticationAuditEvent) { e.RequestID = "private-correlation" },
		func(e *AuthenticationAuditEvent) { e.RequestID = "721b5492-98d1-4d85-bd96-8c7e813c908A" },
	} {
		copy := valid
		change(&copy)
		if ValidAuthenticationAuditMetadata(copy) {
			t.Fatal("unsafe/invalid metadata accepted")
		}
	}
	valid.RequestID = ""
	if !ValidAuthenticationAuditMetadata(valid) {
		t.Fatal("background event required a fabricated request ID")
	}
}

func TestAuditFailurePreservesCauseWithoutFormattingIt(t *testing.T) {
	cause := errors.New("private-credential")
	err := &AuthenticationAuditFailure{Cause: cause, Category: "EmailDelivery"}
	if !errors.Is(err, cause) || err.Error() == cause.Error() {
		t.Fatal("typed failure lost its cause or formatted sensitive text")
	}
}
