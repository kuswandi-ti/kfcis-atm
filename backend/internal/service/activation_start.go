package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"
)

type activationStarter interface {
	StartOrRotate(context.Context, string, string, [sha256.Size]byte, time.Time, time.Time, func(string, uint16) (bool, error)) (string, error)
}

type ActivationStartService struct {
	repository activationStarter
	passwords  activationPasswordVerifier
}

type ActivationStartResult struct {
	ActivationID                  string    `json:"activationId"`
	ActivationCredential          string    `json:"activationCredential"`
	ActivationCredentialExpiresAt time.Time `json:"activationCredentialExpiresAt"`
}

func NewActivationStartService(repository activationStarter, passwords activationPasswordVerifier) (*ActivationStartService, error) {
	if repository == nil || passwords == nil {
		return nil, errors.New("activation repository and password verifier are required")
	}
	return &ActivationStartService{repository: repository, passwords: passwords}, nil
}

// Start creates or rotates a credential after the account is confirmed ready.
func (s *ActivationStartService) Start(ctx context.Context, nik, temporaryPassword string, now time.Time) (ActivationStartResult, error) {
	if s == nil || s.repository == nil || s.passwords == nil || strings.TrimSpace(nik) == "" || temporaryPassword == "" || now.IsZero() {
		return ActivationStartResult{}, errors.New("invalid activation start input")
	}
	credential, err := IssueActivationCredential(now)
	if err != nil {
		return ActivationStartResult{}, err
	}
	id, err := newActivationID()
	if err != nil {
		return ActivationStartResult{}, err
	}
	password := []byte(temporaryPassword)
	defer clear(password)
	activationID, err := s.repository.StartOrRotate(ctx, nik, id, credential.Hash, now.UTC(), credential.ExpiresAt, func(hash string, version uint16) (bool, error) {
		return s.passwords.Verify(password, hash, version)
	})
	if err != nil {
		return ActivationStartResult{}, err
	}
	return ActivationStartResult{ActivationID: activationID, ActivationCredential: credential.Value, ActivationCredentialExpiresAt: credential.ExpiresAt}, nil
}

func newActivationID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", errors.New("generate activation identifier")
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
