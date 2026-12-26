package service

import (
	"crypto/sha256"
	"errors"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

const ActivationCredentialLifetime = 5 * time.Minute

// IssuedActivationCredential is returned once to the client; only Hash and
// ExpiresAt may be persisted.
type IssuedActivationCredential struct {
	Value     string
	Hash      [sha256.Size]byte
	ExpiresAt time.Time
}

// IssueActivationCredential creates a five-minute opaque credential for one
// activation process.
func IssueActivationCredential(now time.Time) (IssuedActivationCredential, error) {
	if now.IsZero() {
		return IssuedActivationCredential{}, errors.New("activation credential issue time is required")
	}
	value, err := security.NewOpaqueToken()
	if err != nil {
		return IssuedActivationCredential{}, err
	}
	return IssuedActivationCredential{
		Value:     value,
		Hash:      security.HashOpaqueToken(value),
		ExpiresAt: now.UTC().Add(ActivationCredentialLifetime),
	}, nil
}
