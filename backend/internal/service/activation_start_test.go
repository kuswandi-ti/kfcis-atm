package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type starterStub struct {
	hash [sha256.Size]byte
	id   string
	err  error
}

func (s *starterStub) StartOrRotate(_ context.Context, _ string, id string, hash [sha256.Size]byte, _, _ time.Time, verify func(string, uint16) (bool, error)) (string, error) {
	matched, err := verify("stored", 1)
	if err != nil {
		return "", err
	}
	if !matched {
		return "", errors.New("incorrect temporary password")
	}
	s.hash = hash
	s.id = id
	if s.err != nil {
		return "", s.err
	}
	return "existing-id", nil
}

func TestActivationStartReturnsOnlyPersistedCredential(t *testing.T) {
	repo := &starterStub{}
	svc, _ := NewActivationStartService(repo, otpPasswordStub{true})
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	result, err := svc.Start(context.Background(), "123", "temporary", now)
	if err != nil || result.ActivationID != "existing-id" || result.ActivationCredentialExpiresAt != now.Add(5*time.Minute) || repo.hash != security.HashOpaqueToken(result.ActivationCredential) {
		t.Fatal("activation credential was not persisted consistently")
	}
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(repo.id) {
		t.Fatal("activation ID is not a UUID v4")
	}
	repo.err = errors.New("database unavailable")
	if result, err = svc.Start(context.Background(), "123", "temporary", now); err == nil || result.ActivationCredential != "" {
		t.Fatal("credential returned on persistence failure")
	}
	repo.err = nil
	svc, _ = NewActivationStartService(repo, otpPasswordStub{false})
	if result, err = svc.Start(context.Background(), "123", "wrong", now); err == nil || result.ActivationCredential != "" {
		t.Fatal("credential returned for incorrect temporary password")
	}
}
