package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type completionRepositoryStub struct {
	credential [sha256.Size]byte
	hash       string
	version    uint16
	calls      int
	err        error
}

func (s *completionRepositoryStub) Complete(_ context.Context, _ string, credential [sha256.Size]byte, hash string, version uint16, _ time.Time) error {
	s.calls++
	s.credential = credential
	s.hash = hash
	s.version = version
	return s.err
}

type completionHasherStub struct {
	calls int
	err   error
}

func (s *completionHasherStub) Hash(_ []byte) (string, uint16, error) {
	s.calls++
	if s.err != nil {
		return "", 0, s.err
	}
	return "synthetic-hash", 2, nil
}

func TestActivationCompleteValidatesThenHashesAndPersists(t *testing.T) {
	repo := &completionRepositoryStub{}
	hasher := &completionHasherStub{}
	svc, _ := NewActivationCompleteService(repo, hasher)
	now := time.Now()
	if err := svc.Complete(context.Background(), "id", "credential", "valid123", "valid123", now); err != nil || repo.calls != 1 || hasher.calls != 1 || repo.hash != "synthetic-hash" || repo.version != 2 || repo.credential != security.HashOpaqueToken("credential") {
		t.Fatal("valid completion was not persisted")
	}
	if err := svc.Complete(context.Background(), "id", "credential", "bad pass", "bad pass", now); !errors.Is(err, ErrActivationPasswordInvalid) || repo.calls != 1 || hasher.calls != 1 {
		t.Fatal("invalid password reached hasher or repository")
	}
	hasher.err = errors.New("hash failure")
	if err := svc.Complete(context.Background(), "id", "credential", "valid123", "valid123", now); err == nil || repo.calls != 1 {
		t.Fatal("hash failure was hidden or persisted")
	}
}
