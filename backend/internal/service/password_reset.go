package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type passwordResetRepository interface {
	IssuePasswordReset(context.Context, string, string, [sha256.Size]byte, time.Time) (*domain.PasswordResetDelivery, error)
	RecordPasswordResetDelivery(context.Context, string, bool) error
	ValidatePasswordReset(context.Context, [sha256.Size]byte, time.Time) error
	PasswordResetStatus(context.Context, string, [sha256.Size]byte, time.Time) (domain.PasswordResetStatus, error)
	CompletePasswordReset(context.Context, [sha256.Size]byte, []byte, time.Time, func([]byte) (string, uint16, error)) error
}

type passwordResetEmailSender interface {
	SendPasswordReset(context.Context, string, string, string) error
}

// PasswordResetService owns the separate email-link reset lifecycle.
type PasswordResetService struct {
	repository passwordResetRepository
	hasher     passwordHasher
	sender     passwordResetEmailSender
	linkBase   string
	logger     *slog.Logger
}

func NewPasswordResetService(repository passwordResetRepository, hasher passwordHasher, sender passwordResetEmailSender, linkBase string, logger *slog.Logger) (*PasswordResetService, error) {
	if repository == nil || hasher == nil || sender == nil || logger == nil {
		return nil, errors.New("password reset dependencies are required")
	}
	return &PasswordResetService{repository: repository, hasher: hasher, sender: sender, linkBase: strings.TrimSpace(linkBase), logger: logger}, nil
}

// Request returns the same successful result for registered and unregistered email addresses.
func (s *PasswordResetService) Request(ctx context.Context, email string, now time.Time) error {
	if s == nil || s.repository == nil || s.sender == nil || now.IsZero() {
		return domain.ErrPasswordManagementInvalid
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || strings.ContainsAny(email, "\r\n \t") || len(email) > 254 {
		return domain.ErrPasswordManagementInvalid
	}
	token, err := security.NewOpaqueToken()
	if err != nil {
		return err
	}
	requestID := uuid.NewString()
	delivery, err := s.repository.IssuePasswordReset(ctx, strings.ToLower(email), requestID, security.HashOpaqueToken(token), now.UTC())
	if err != nil || delivery == nil {
		return err
	}
	link, err := resetLinkFragment(s.linkBase, delivery.RequestID, token)
	if err == nil {
		err = s.sender.SendPasswordReset(ctx, delivery.Email, link, delivery.RequestID)
	}
	// Provider/configuration failures do not change the generic request response.
	if auditErr := s.repository.RecordPasswordResetDelivery(ctx, delivery.RequestID, err == nil); auditErr != nil {
		s.logger.ErrorContext(ctx, "authentication audit persistence failed", "request_id", domain.RequestID(ctx),
			"event_type", "PasswordResetDelivery", "error", "audit_write_failed")
	}
	return nil
}

func (s *PasswordResetService) Validate(ctx context.Context, token string, now time.Time) error {
	if s == nil || s.repository == nil || !security.ValidOpaqueToken(token) || now.IsZero() {
		return domain.ErrPasswordResetTokenInvalid
	}
	return s.repository.ValidatePasswordReset(ctx, security.HashOpaqueToken(token), now.UTC())
}

func (s *PasswordResetService) Status(ctx context.Context, id, token string, now time.Time) (domain.PasswordResetStatus, error) {
	if s == nil || s.repository == nil || id == "" || !security.ValidOpaqueToken(token) || now.IsZero() {
		return domain.PasswordResetStatus{}, domain.ErrPasswordResetTokenInvalid
	}
	return s.repository.PasswordResetStatus(ctx, id, security.HashOpaqueToken(token), now.UTC())
}

func (s *PasswordResetService) Complete(ctx context.Context, token, password, confirmation string, now time.Time) error {
	if s == nil || s.repository == nil || s.hasher == nil || !security.ValidOpaqueToken(token) || now.IsZero() {
		return domain.ErrPasswordResetTokenInvalid
	}
	if err := ValidatePersonalPassword(password, confirmation); err != nil {
		return err
	}
	value := []byte(password)
	defer clear(value)
	return s.repository.CompletePasswordReset(ctx, security.HashOpaqueToken(token), value, now.UTC(), s.hasher.Hash)
}

func resetLinkFragment(base, requestID, token string) (string, error) {
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return "", errors.New("password reset link base URL is invalid or not configured")
	}
	fragment := url.Values{}
	fragment.Set("resetRequestId", requestID)
	fragment.Set("token", token)
	parsed.Fragment = fragment.Encode()
	return parsed.String(), nil
}
