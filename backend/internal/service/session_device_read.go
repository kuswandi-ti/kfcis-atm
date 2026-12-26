package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type deviceReader interface {
	ReadDevices(context.Context, [sha256.Size]byte, string, time.Time) ([]domain.ActiveDevice, bool, error)
}
type SessionDeviceReader struct{ repository deviceReader }

func NewSessionDeviceReader(repository deviceReader) (*SessionDeviceReader, error) {
	if repository == nil {
		return nil, errors.New("device repository is required")
	}
	return &SessionDeviceReader{repository: repository}, nil
}

func (s *SessionDeviceReader) List(ctx context.Context, token string, now time.Time) ([]domain.ActiveDevice, error) {
	if s == nil || s.repository == nil || token == "" || now.IsZero() {
		return nil, domain.ErrSessionInvalid
	}
	devices, _, err := s.repository.ReadDevices(ctx, security.HashOpaqueToken(token), "", now.UTC())
	return devices, err
}

func (s *SessionDeviceReader) Status(ctx context.Context, token, target string, now time.Time) (bool, error) {
	if s == nil || s.repository == nil || token == "" || now.IsZero() {
		return false, domain.ErrSessionInvalid
	}
	id, err := uuid.Parse(target)
	if err != nil || id.Version() != 4 || id.Variant() != uuid.RFC4122 || strings.ToLower(target) != id.String() {
		return false, domain.ErrDeviceNotFound
	}
	_, active, err := s.repository.ReadDevices(ctx, security.HashOpaqueToken(token), id.String(), now.UTC())
	return active, err
}
