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

var ErrActivationIssueRejected = errors.New("activation OTP issuance rejected")
var ErrOTPResendLimited = errors.New("activation OTP resend is temporarily limited")

type otpIssueRepository interface {
	IssueOTP(context.Context, string, [sha256.Size]byte, time.Time, func(domain.ActivationIssueState) (domain.ActivationIssue, error)) error
}
type activationPasswordVerifier interface {
	Verify([]byte, string, uint16) (bool, error)
}

// ActivationOTPIssuer sends OTPs only after verifying activation prerequisites.
type ActivationOTPIssuer struct {
	repository otpIssueRepository
	passwords  activationPasswordVerifier
	hasher     *security.ActivationOTPHasher
	sender     ActivationOTPEmailSender
	now        func() time.Time
}

func NewActivationOTPIssuer(repository otpIssueRepository, passwords activationPasswordVerifier, hasher *security.ActivationOTPHasher, sender ActivationOTPEmailSender) (*ActivationOTPIssuer, error) {
	if repository == nil || passwords == nil || hasher == nil || sender == nil {
		return nil, errors.New("OTP issuer dependencies are required")
	}
	return &ActivationOTPIssuer{repository: repository, passwords: passwords, hasher: hasher, sender: sender, now: time.Now}, nil
}

// Issue sends the first OTP after email and temporary-password verification;
// resend uses the already verified activation process and applies its quota.
func (s *ActivationOTPIssuer) Issue(ctx context.Context, activationID, credential, email, temporaryPassword string, resend bool) error {
	if s == nil || s.repository == nil || s.now == nil || activationID == "" || credential == "" {
		return ErrActivationIssueRejected
	}
	activationID = strings.ToLower(activationID)
	startedAt := s.now().UTC()
	return s.repository.IssueOTP(ctx, activationID, security.HashOpaqueToken(credential), startedAt, func(state domain.ActivationIssueState) (_ domain.ActivationIssue, resultErr error) {
		defer func() {
			if resultErr == nil {
				return
			}
			var classified *domain.AuthenticationAuditFailure
			if errors.As(resultErr, &classified) {
				return
			}
			category := "Technical"
			switch {
			case errors.Is(resultErr, ErrOTPResendLimited):
				category = "RateLimit"
			case errors.Is(resultErr, ErrActivationIssueRejected):
				category = "Validation"
			case errors.Is(resultErr, domain.ErrActivationEmailMismatch):
				category = "EmailMismatch"
			case errors.Is(resultErr, domain.ErrActivationEmailDuplicate):
				category = "DuplicateEmail"
			case errors.Is(resultErr, domain.ErrActivationPasswordInvalid):
				category = "Credentials"
			}
			resultErr = &domain.AuthenticationAuditFailure{Cause: resultErr, Category: category}
		}()
		count := state.ResendCount
		if resend {
			if state.DuplicateEmail {
				return domain.ActivationIssue{}, domain.ErrActivationEmailDuplicate
			}
			if state.Status != "InProgress" || state.LastSentAt == nil {
				return domain.ActivationIssue{}, ErrActivationIssueRejected
			}
			if state.ResendLockedUntil != nil {
				if startedAt.Before(*state.ResendLockedUntil) {
					return domain.ActivationIssue{}, ErrOTPResendLimited
				}
				count = 0
			}
			if startedAt.Before(state.LastSentAt.Add(time.Minute)) || count >= 5 {
				return domain.ActivationIssue{}, ErrOTPResendLimited
			}
		} else {
			if state.Status != "Ready" || temporaryPassword == "" {
				return domain.ActivationIssue{}, ErrActivationIssueRejected
			}
			if state.Email != email {
				return domain.ActivationIssue{}, domain.ErrActivationEmailMismatch
			}
			if state.DuplicateEmail {
				return domain.ActivationIssue{}, domain.ErrActivationEmailDuplicate
			}
			password := []byte(temporaryPassword)
			matched, err := s.passwords.Verify(password, state.PasswordHash, state.PasswordPepperVersion)
			clear(password)
			if err != nil {
				return domain.ActivationIssue{}, err
			}
			if !matched {
				return domain.ActivationIssue{}, domain.ErrActivationPasswordInvalid
			}
		}
		otp, err := security.NewActivationOTP()
		if err != nil {
			return domain.ActivationIssue{}, err
		}
		hash, version, err := s.hasher.Digest(activationID, otp)
		if err != nil {
			return domain.ActivationIssue{}, err
		}
		id, err := newActivationID()
		if err != nil {
			return domain.ActivationIssue{}, err
		}
		if err = s.sender.SendActivationOTP(ctx, state.Email, otp, id); err != nil {
			return domain.ActivationIssue{}, &domain.AuthenticationAuditFailure{Cause: err, Category: "EmailDelivery"}
		}
		sentAt := s.now().UTC()
		if sentAt.Before(startedAt) {
			return domain.ActivationIssue{}, errors.New("clock moved backwards during OTP delivery")
		}
		var lockedUntil *time.Time
		if resend {
			count++
			if count == 5 {
				value := sentAt.Add(24 * time.Hour)
				lockedUntil = &value
			}
		}
		return domain.ActivationIssue{ID: id, Hash: hash, KeyVersion: version, SentAt: sentAt, ResendCount: count, ResendLockedUntil: lockedUntil}, nil
	})
}
