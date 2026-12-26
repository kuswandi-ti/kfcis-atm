package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type accessValidator interface {
	ValidateAccess(context.Context, [sha256.Size]byte, time.Time) (domain.CurrentSession, error)
}

type SessionValidateService struct{ repository accessValidator }

func NewSessionValidateService(repository accessValidator) (*SessionValidateService, error) {
	if repository == nil {
		return nil, errors.New("session repository is required")
	}
	return &SessionValidateService{repository: repository}, nil
}

// Validate obtains identity from the server-side session and opaque token.
func (s *SessionValidateService) Validate(ctx context.Context, token string, now time.Time) (domain.CurrentSession, error) {
	if s == nil || s.repository == nil || token == "" || now.IsZero() {
		return domain.CurrentSession{}, domain.ErrSessionInvalid
	}
	return s.repository.ValidateAccess(ctx, security.HashOpaqueToken(token), now.UTC())
}
