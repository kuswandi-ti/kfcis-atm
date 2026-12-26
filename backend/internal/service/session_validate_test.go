package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type accessValidationStub struct {
	digest [32]byte
	result domain.CurrentSession
	err    error
}

func (s *accessValidationStub) ValidateAccess(_ context.Context, digest [sha256.Size]byte, _ time.Time) (domain.CurrentSession, error) {
	s.digest = digest
	return s.result, s.err
}

func TestValidateSessionUsesTokenDigest(t *testing.T) {
	repo := &accessValidationStub{result: domain.CurrentSession{NIK: "synthetic"}}
	svc, _ := NewSessionValidateService(repo)
	session, err := svc.Validate(context.Background(), "token", time.Now())
	if err != nil || session.NIK != "synthetic" || repo.digest != security.HashOpaqueToken("token") {
		t.Fatal("session validation did not use token digest")
	}
	repo.err = errors.New("database failure")
	if _, err = svc.Validate(context.Background(), "token", time.Now()); err == nil {
		t.Fatal("database failure hidden")
	}
}
