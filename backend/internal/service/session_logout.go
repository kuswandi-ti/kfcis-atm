package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type currentSessionRevoker interface {
	LogoutCurrent(context.Context, [sha256.Size]byte, time.Time) error
}
type SessionLogoutService struct{ repository currentSessionRevoker }

func NewSessionLogoutService(repository currentSessionRevoker) (*SessionLogoutService, error) {
	if repository == nil {
		return nil, errors.New("session repository is required")
	}
	return &SessionLogoutService{repository: repository}, nil
}

func (s *SessionLogoutService) Logout(ctx context.Context, token string, now time.Time) error {
	if s == nil || s.repository == nil || token == "" || now.IsZero() {
		return domain.ErrSessionInvalid
	}
	return s.repository.LogoutCurrent(ctx, security.HashOpaqueToken(token), now.UTC())
}
