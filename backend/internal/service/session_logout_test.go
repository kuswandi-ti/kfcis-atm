package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type logoutStub struct {
	digest [32]byte
	err    error
}

func (s *logoutStub) LogoutCurrent(_ context.Context, digest [sha256.Size]byte, _ time.Time) error {
	s.digest = digest
	return s.err
}

func TestLogoutUsesOnlyTokenDigest(t *testing.T) {
	repo := &logoutStub{}
	svc, _ := NewSessionLogoutService(repo)
	if err := svc.Logout(context.Background(), "token", time.Now()); err != nil || repo.digest != security.HashOpaqueToken("token") {
		t.Fatal("logout did not use digest")
	}
	repo.err = errors.New("database error")
	if err := svc.Logout(context.Background(), "token", time.Now()); err == nil {
		t.Fatal("database error hidden")
	}
}
