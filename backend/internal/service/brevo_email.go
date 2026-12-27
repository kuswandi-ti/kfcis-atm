package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
)

const brevoEmailsEndpoint = "https://api.brevo.com/v3/smtp/email"

// EmailSender supports the transactional messages used by authentication.
type EmailSender interface {
	ActivationOTPEmailSender
	SendPasswordReset(context.Context, string, string, string) error
	SendPasswordChanged(context.Context, string, string) error
}

// NewEmailSender creates the sender selected by EMAIL_PROVIDER.
func NewEmailSender(cfg config.EmailConfig) (EmailSender, error) {
	switch cfg.Provider {
	case "resend":
		return NewResendEmailSender(cfg.Resend)
	case "brevo":
		return NewBrevoEmailSender(cfg.Brevo)
	default:
		return nil, errors.New("email provider configuration is invalid")
	}
}

// BrevoEmailSender sends transactional messages through Brevo's HTTPS API.
type BrevoEmailSender struct {
	apiKey   string
	from     brevoSenderAddress
	client   *http.Client
	endpoint string
}

type brevoSenderAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

func NewBrevoEmailSender(cfg config.BrevoEmailConfig) (*BrevoEmailSender, error) {
	return newBrevoEmailSender(cfg, &http.Client{Timeout: cfg.RequestTimeout}, brevoEmailsEndpoint)
}

func newBrevoEmailSender(cfg config.BrevoEmailConfig, client *http.Client, endpoint string) (*BrevoEmailSender, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("email provider API key is required")
	}
	if client == nil || client.Timeout <= 0 {
		return nil, errors.New("email provider HTTP client with a positive timeout is required")
	}
	if endpoint == "" {
		return nil, errors.New("email provider endpoint is required")
	}
	address, err := mail.ParseAddress(cfg.FromEmail)
	if err != nil || address.Address != cfg.FromEmail || strings.ContainsAny(cfg.FromEmail, "\r\n") {
		return nil, errors.New("email provider sender email is invalid")
	}
	if strings.ContainsAny(cfg.FromName, "\r\n") {
		return nil, errors.New("email provider sender name is invalid")
	}
	return &BrevoEmailSender{
		apiKey:   cfg.APIKey,
		from:     brevoSenderAddress{Email: cfg.FromEmail, Name: cfg.FromName},
		client:   client,
		endpoint: endpoint,
	}, nil
}

func (s *BrevoEmailSender) SendActivationOTP(ctx context.Context, recipient, otp, idempotencyKey string) error {
	if len(otp) != 6 {
		return errors.New("activation OTP must contain six digits")
	}
	for _, digit := range otp {
		if digit < '0' || digit > '9' {
			return errors.New("activation OTP must contain six digits")
		}
	}
	return s.sendMessage(ctx, recipient, "Kode verifikasi aktivasi Mobile App KFCIS", fmt.Sprintf(
		"Kode verifikasi aktivasi Mobile App KFCIS Anda adalah %s. Kode berlaku selama 5 menit. Jangan berikan kode ini kepada siapa pun.", otp), idempotencyKey)
}

func (s *BrevoEmailSender) SendPasswordReset(ctx context.Context, recipient, link, idempotencyKey string) error {
	return s.sendMessage(ctx, recipient, "Tautan reset kata sandi Mobile App KFCIS", "Gunakan tautan berikut untuk mengatur ulang kata sandi Anda. Tautan berlaku selama 30 menit dan hanya dapat digunakan satu kali.\n\n"+link, idempotencyKey)
}

func (s *BrevoEmailSender) SendPasswordChanged(ctx context.Context, recipient, idempotencyKey string) error {
	return s.sendMessage(ctx, recipient, "Kata sandi Mobile App KFCIS telah diubah", "Kata sandi akun Mobile App KFCIS Anda telah diubah. Jika Anda tidak melakukan perubahan ini, segera hubungi pengurus koperasi.", idempotencyKey)
}

func (s *BrevoEmailSender) sendMessage(ctx context.Context, recipient, subject, text, idempotencyKey string) error {
	if s == nil || ctx == nil {
		return errors.New("email sender and request context are required")
	}
	address, err := mail.ParseAddress(recipient)
	if err != nil || address.Address != recipient || strings.ContainsAny(recipient, "\r\n") {
		return errors.New("email recipient is invalid")
	}
	if idempotencyKey == "" || len(idempotencyKey) > 256 || strings.ContainsAny(idempotencyKey, "\r\n") {
		return errors.New("email idempotency key is invalid")
	}
	payload, err := json.Marshal(map[string]any{
		"sender":      s.from,
		"to":          []brevoSenderAddress{{Email: recipient}},
		"subject":     subject,
		"textContent": text,
		"headers":     map[string]string{"IdempotencyKey": idempotencyKey},
	})
	if err != nil {
		return errors.New("encode email request")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(payload))
	if err != nil {
		return errors.New("create email request")
	}
	request.Header.Set("api-key", s.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	response, err := s.client.Do(request)
	if err != nil {
		return errors.New("email provider request failed")
	}
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64*1024))
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("email provider request returned HTTP status %d", response.StatusCode)
	}
	return nil
}

var _ EmailSender = (*BrevoEmailSender)(nil)
