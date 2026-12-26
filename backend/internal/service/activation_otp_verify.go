package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

var ErrOTPInvalid = errors.New("activation OTP is invalid or unavailable")

type otpVerifierRepository interface {
	VerifyOTP(context.Context, string, [sha256.Size]byte, time.Time, func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error)) (bool, error)
}

// ActivationOTPVerifier verifies an OTP without exposing its value to storage.
type ActivationOTPVerifier struct {
	repository otpVerifierRepository
	hasher     *security.ActivationOTPHasher
}

func NewActivationOTPVerifier(repository otpVerifierRepository, hasher *security.ActivationOTPHasher) (*ActivationOTPVerifier, error) {
	if repository == nil || hasher == nil {
		return nil, errors.New("OTP repository and hasher are required")
	}
	return &ActivationOTPVerifier{repository: repository, hasher: hasher}, nil
}

// Verify locks the relevant rows, checks expiry and records each failed attempt.
func (s *ActivationOTPVerifier) Verify(ctx context.Context, activationID, credential, otp string, now time.Time) error {
	if s == nil || s.repository == nil || activationID == "" || credential == "" || now.IsZero() {
		return ErrOTPInvalid
	}
	if len(otp) != 6 {
		return ErrOTPInvalid
	}
	for _, digit := range otp {
		if digit < '0' || digit > '9' {
			return ErrOTPInvalid
		}
	}
	now = now.UTC()
	activationID = strings.ToLower(activationID)
	verified, err := s.repository.VerifyOTP(ctx, activationID, security.HashOpaqueToken(credential), now, func(state domain.ActivationOTPState) (domain.ActivationOTPDecision, error) {
		decision := domain.ActivationOTPDecision{Status: "Active", FailedAttempts: state.FailedAttempts}
		if state.FailedAttempts < 0 || state.FailedAttempts >= 3 {
			return decision, errors.New("invalid stored OTP attempt count")
		}
		if !now.Before(state.ExpiresAt) {
			decision.Status = "Expired"
			decision.TerminalAt = &now
			return decision, nil
		}
		matches, err := s.hasher.Verify(state.KeyVersion, activationID, otp, state.Hash)
		if err != nil {
			return decision, err
		}
		if matches {
			decision.Status = "Verified"
			decision.VerifiedAt = &now
			decision.TerminalAt = &now
			return decision, nil
		}
		decision.FailedAttempts++
		if decision.FailedAttempts == 3 {
			decision.Status = "Locked"
			decision.TerminalAt = &now
		}
		return decision, nil
	})
	if err != nil {
		return err
	}
	if !verified {
		return ErrOTPInvalid
	}
	return nil
}
