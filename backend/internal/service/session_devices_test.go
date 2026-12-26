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

type deviceLogoutStub struct {
	digest [32]byte
	target string
	others bool
	calls  int
}

func (s *deviceLogoutStub) LogoutDevices(_ context.Context, digest [sha256.Size]byte, target string, others bool, _ time.Time) error {
	s.digest = digest
	s.target = target
	s.others = others
	s.calls++
	return nil
}

func TestDeviceLogoutUsesAuthenticatedToken(t *testing.T) {
	repo := &deviceLogoutStub{}
	svc, _ := NewSessionDevicesService(repo)
	now := time.Now()
	id := "623e4567-e89b-42d3-a456-426614174000"
	if err := svc.LogoutDevice(context.Background(), "token", id, now); err != nil || repo.digest != security.HashOpaqueToken("token") || repo.target != id || repo.others {
		t.Fatal("invalid target logout")
	}
	if err := svc.LogoutOthers(context.Background(), "token", now); err != nil || !repo.others || repo.target != "" {
		t.Fatal("invalid other-device logout")
	}
	if err := svc.LogoutDevice(context.Background(), "token", "bad-id", now); !errors.Is(err, domain.ErrDeviceNotFound) || repo.calls != 2 {
		t.Fatal("invalid device ID reached repository")
	}
}
