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

type deviceSessionRepository interface {
	LogoutDevices(context.Context, [sha256.Size]byte, string, bool, time.Time) error
}
type SessionDevicesService struct{ repository deviceSessionRepository }

func NewSessionDevicesService(repository deviceSessionRepository) (*SessionDevicesService, error) {
	if repository == nil {
		return nil, errors.New("device session repository is required")
	}
	return &SessionDevicesService{repository: repository}, nil
}

func (s *SessionDevicesService) LogoutDevice(ctx context.Context, token, target string, now time.Time) error {
	if s == nil || s.repository == nil || token == "" || now.IsZero() {
		return domain.ErrSessionInvalid
	}
	id, err := uuid.Parse(target)
	if err != nil || id.Version() != 4 || id.Variant() != uuid.RFC4122 || strings.ToLower(target) != id.String() {
		return domain.ErrDeviceNotFound
	}
	return s.repository.LogoutDevices(ctx, security.HashOpaqueToken(token), id.String(), false, now.UTC())
}

func (s *SessionDevicesService) LogoutOthers(ctx context.Context, token string, now time.Time) error {
	if s == nil || s.repository == nil || token == "" || now.IsZero() {
		return domain.ErrSessionInvalid
	}
	return s.repository.LogoutDevices(ctx, security.HashOpaqueToken(token), "", true, now.UTC())
}
