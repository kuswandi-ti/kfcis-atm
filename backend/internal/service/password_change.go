package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type passwordChangeRepository interface {
	ChangePassword(context.Context, [sha256.Size]byte, []byte, []byte, time.Time, func([]byte, string, uint16) (bool, error), func([]byte) (string, uint16, error)) (string, error)
	RecordPasswordChangeEmailFailure(context.Context, [sha256.Size]byte) error
}

type passwordChangeEmailSender interface {
	SendPasswordChanged(context.Context, string, string) error
}

type passwordHasher interface {
	Hash([]byte) (string, uint16, error)
	Verify([]byte, string, uint16) (bool, error)
}

// PasswordChangeService changes a signed-in member password and retains the current session.
type PasswordChangeService struct {
	repository passwordChangeRepository
	hasher     passwordHasher
	sender     passwordChangeEmailSender
	logger     *slog.Logger
}

func NewPasswordChangeService(repository passwordChangeRepository, hasher passwordHasher, sender passwordChangeEmailSender, logger *slog.Logger) (*PasswordChangeService, error) {
	if repository == nil || hasher == nil || sender == nil || logger == nil {
		return nil, errors.New("password change dependencies are required")
	}
	return &PasswordChangeService{repository: repository, hasher: hasher, sender: sender, logger: logger}, nil
}

func (s *PasswordChangeService) Change(ctx context.Context, accessToken, currentPassword, newPassword, confirmation string, now time.Time) error {
	if s == nil || s.repository == nil || s.hasher == nil || s.sender == nil || accessToken == "" || currentPassword == "" || now.IsZero() {
		return domain.ErrPasswordManagementInvalid
	}
	if err := ValidatePersonalPassword(newPassword, confirmation); err != nil {
		return err
	}
	current := []byte(currentPassword)
	newValue := []byte(newPassword)
	defer clear(current)
	defer clear(newValue)
	digest := sha256.Sum256([]byte(accessToken))
	email, err := s.repository.ChangePassword(ctx, digest, current, newValue, now.UTC(), s.hasher.Verify, s.hasher.Hash)
	if err != nil {
		return err
	}
	if err = s.sender.SendPasswordChanged(ctx, email, "password-change-"+uuid.NewString()); err != nil {
		// The password transaction has committed; delivery failure cannot make it safe to retry.
		if auditErr := s.repository.RecordPasswordChangeEmailFailure(ctx, digest); auditErr != nil {
			s.logger.ErrorContext(ctx, "authentication audit persistence failed", "request_id", domain.RequestID(ctx),
				"event_type", "PasswordChangeEmailFailed", "error", "audit_write_failed")
		}
	}
	return nil
}
