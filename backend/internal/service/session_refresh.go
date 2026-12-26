package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type refreshRepository interface {
	RotateRefresh(context.Context, [sha256.Size]byte, domain.SessionTokenHashes, time.Time) error
}

type SessionRefreshService struct{ repository refreshRepository }

func NewSessionRefreshService(repository refreshRepository) (*SessionRefreshService, error) {
	if repository == nil {
		return nil, errors.New("refresh repository is required")
	}
	return &SessionRefreshService{repository: repository}, nil
}

// Refresh returns newly rotated opaque tokens only after persistence succeeds.
func (s *SessionRefreshService) Refresh(ctx context.Context, token string, now time.Time) (IssuedSessionTokens, error) {
	if s == nil || s.repository == nil || token == "" || now.IsZero() {
		return IssuedSessionTokens{}, domain.ErrSessionInvalid
	}
	tokens, err := issueSessionTokens(now)
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	id, err := newActivationID()
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	next := domain.SessionTokenHashes{Access: tokens.AccessHash, Refresh: tokens.RefreshHash, RefreshID: id, AccessExpiresAt: tokens.AccessTokenExpiresAt, RefreshExpiresAt: tokens.RefreshTokenExpiresAt}
	if err = s.repository.RotateRefresh(ctx, security.HashOpaqueToken(token), next, now.UTC()); err != nil {
		return IssuedSessionTokens{}, err
	}
	return tokens, nil
}
