package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type activationStatusStub struct {
	hash   [sha256.Size]byte
	status string
	err    error
}

func (s *activationStatusStub) Status(_ context.Context, _ string, hash [sha256.Size]byte, _ time.Time) (string, error) {
	s.hash = hash
	return s.status, s.err
}

func TestActivationStatusUsesCredentialHashAndPropagatesFailure(t *testing.T) {
	repo := &activationStatusStub{status: "InProgress"}
	svc, _ := NewActivationStatusService(repo)
	status, err := svc.Status(context.Background(), "id", "credential", time.Now())
	if err != nil || status != "InProgress" || repo.hash != security.HashOpaqueToken("credential") {
		t.Fatal("status did not use hashed credential")
	}
	repo.err = errors.New("database unavailable")
	if _, err = svc.Status(context.Background(), "id", "credential", time.Now()); err == nil {
		t.Fatal("database failure was hidden")
	}
}
