package service

import (
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

func TestIssueActivationCredentialSetsFiveMinuteExpiryAndDigest(t *testing.T) {
	now := time.Date(2026, 12, 26, 1, 2, 3, 0, time.FixedZone("test", 7*60*60))
	issued, err := IssueActivationCredential(now)
	if err != nil {
		t.Fatal(err)
	}
	if issued.Value == "" {
		t.Fatal("activation credential is empty")
	}
	if got, want := issued.ExpiresAt, now.UTC().Add(5*time.Minute); !got.Equal(want) {
		t.Fatalf("expiresAt = %s, want %s", got, want)
	}
	if issued.Hash != security.HashOpaqueToken(issued.Value) {
		t.Fatal("stored activation credential digest does not match issued value")
	}
}

func TestIssueActivationCredentialRequiresIssueTime(t *testing.T) {
	if _, err := IssueActivationCredential(time.Time{}); err == nil {
		t.Fatal("IssueActivationCredential() error = nil, want missing-time error")
	}
}
