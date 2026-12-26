package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type activationCompleter interface {
	Complete(context.Context, string, [sha256.Size]byte, string, uint16, time.Time) error
}

type activationPasswordHasher interface {
	Hash([]byte) (string, uint16, error)
}

// ActivationCompleteService validates and hashes a new activation password.
type ActivationCompleteService struct {
	repository activationCompleter
	hasher     activationPasswordHasher
}

func NewActivationCompleteService(repository activationCompleter, hasher activationPasswordHasher) (*ActivationCompleteService, error) {
	if repository == nil || hasher == nil {
		return nil, errors.New("activation repository and password hasher are required")
	}
	return &ActivationCompleteService{repository: repository, hasher: hasher}, nil
}

func (s *ActivationCompleteService) Complete(ctx context.Context, id, credential, password, confirmation string, now time.Time) error {
	if s == nil || s.repository == nil || s.hasher == nil || id == "" || credential == "" || now.IsZero() {
		return errors.New("invalid activation completion input")
	}
	if err := ValidateActivationPassword(password, confirmation); err != nil {
		return err
	}
	passwordBytes := []byte(password)
	defer clear(passwordBytes)
	hash, version, err := s.hasher.Hash(passwordBytes)
	if err != nil {
		return err
	}
	return s.repository.Complete(ctx, id, security.HashOpaqueToken(credential), hash, version, now.UTC())
}
