package service

import (
	"crypto/sha256"
	"errors"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

const accessTokenLifetime = 15 * time.Minute
const refreshInactivityLifetime = 30 * 24 * time.Hour

// IssuedSessionTokens contains plaintext values only for the response and
// digests for storage. Never log or persist the plaintext fields.
type IssuedSessionTokens struct {
	TokenType             string            `json:"tokenType"`
	AccessToken           string            `json:"accessToken"`
	AccessTokenExpiresAt  time.Time         `json:"accessTokenExpiresAt"`
	RefreshToken          string            `json:"refreshToken"`
	RefreshTokenExpiresAt time.Time         `json:"refreshTokenExpiresAt"`
	AccessHash            [sha256.Size]byte `json:"-"`
	RefreshHash           [sha256.Size]byte `json:"-"`
}

func issueSessionTokens(now time.Time) (IssuedSessionTokens, error) {
	if now.IsZero() {
		return IssuedSessionTokens{}, errors.New("session token issue time is required")
	}
	access, err := security.NewOpaqueToken()
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	refresh, err := security.NewOpaqueToken()
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	now = now.UTC()
	return IssuedSessionTokens{TokenType: "Bearer", AccessToken: access, AccessTokenExpiresAt: now.Add(accessTokenLifetime), RefreshToken: refresh, RefreshTokenExpiresAt: now.Add(refreshInactivityLifetime), AccessHash: security.HashOpaqueToken(access), RefreshHash: security.HashOpaqueToken(refresh)}, nil
}
