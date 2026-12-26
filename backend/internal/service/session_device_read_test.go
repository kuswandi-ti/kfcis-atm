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

type deviceReadStub struct {
	digest [32]byte
	target string
	calls  int
	err    error
}

func (s *deviceReadStub) ReadDevices(_ context.Context, digest [sha256.Size]byte, target string, _ time.Time) ([]domain.ActiveDevice, bool, error) {
	s.digest = digest
	s.target = target
	s.calls++
	return []domain.ActiveDevice{{DeviceID: "synthetic"}}, true, s.err
}

func TestDeviceReaderUsesTokenAndValidatesIdentifiers(t *testing.T) {
	if _, err := NewSessionDeviceReader(nil); err == nil {
		t.Fatal("nil repository accepted")
	}
	repo := &deviceReadStub{}
	svc, _ := NewSessionDeviceReader(repo)
	now := time.Now()
	id := "623e4567-e89b-42d3-a456-426614174000"
	devices, err := svc.List(context.Background(), "token", now)
	if err != nil || len(devices) != 1 || repo.digest != security.HashOpaqueToken("token") || repo.target != "" {
		t.Fatal("device list did not use authenticated token")
	}
	active, err := svc.Status(context.Background(), "token", id, now)
	if err != nil || !active || repo.target != id {
		t.Fatal("device status not requested")
	}
	for _, invalid := range []string{"bad-id", "623e4567e89b42d3a456426614174000"} {
		if _, err := svc.Status(context.Background(), "token", invalid, now); !errors.Is(err, domain.ErrDeviceNotFound) {
			t.Fatal("invalid ID accepted")
		}
	}
	if repo.calls != 2 {
		t.Fatal("invalid ID reached repository")
	}
	if _, err := svc.List(context.Background(), "", now); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatal("empty token accepted")
	}
	repo.err = domain.ErrDeviceNotFound
	if _, err := svc.Status(context.Background(), "token", id, now); !errors.Is(err, domain.ErrDeviceNotFound) {
		t.Fatal("ownership error hidden")
	}
}
