package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type activationStatusReader interface {
	Status(context.Context, string, [sha256.Size]byte, time.Time) (string, error)
}

type ActivationStatusService struct{ repository activationStatusReader }

func NewActivationStatusService(repository activationStatusReader) (*ActivationStatusService, error) {
	if repository == nil {
		return nil, errors.New("activation status repository is required")
	}
	return &ActivationStatusService{repository: repository}, nil
}

func (s *ActivationStatusService) Status(ctx context.Context, activationID, credential string, now time.Time) (string, error) {
	if s == nil || s.repository == nil || activationID == "" || credential == "" || now.IsZero() {
		return "", errors.New("invalid activation status input")
	}
	return s.repository.Status(ctx, activationID, security.HashOpaqueToken(credential), now.UTC())
}
