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

const resendEmailsEndpoint = "https://api.resend.com/emails"

// ActivationOTPEmailSender delivers activation OTP messages without exposing
// the code through API responses or logs.
type ActivationOTPEmailSender interface {
	SendActivationOTP(context.Context, string, string, string) error
}

// ResendEmailSender sends transactional activation email through Resend's
// HTTPS API. It never records the provider response body.
type ResendEmailSender struct {
	apiKey   string
	from     string
	client   *http.Client
	endpoint string
}

// NewResendEmailSender creates a sender using a fixed Resend API endpoint.
func NewResendEmailSender(cfg config.ResendEmailConfig) (*ResendEmailSender, error) {
	return newResendEmailSender(cfg, &http.Client{Timeout: cfg.RequestTimeout}, resendEmailsEndpoint)
}

func newResendEmailSender(cfg config.ResendEmailConfig, client *http.Client, endpoint string) (*ResendEmailSender, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("email provider API key is required")
	}
	if client == nil || client.Timeout <= 0 {
		return nil, errors.New("email provider HTTP client with a positive timeout is required")
	}
	if endpoint == "" {
		return nil, errors.New("email provider endpoint is required")
	}
	fromAddress, err := mail.ParseAddress(cfg.FromEmail)
	if err != nil || fromAddress.Address != cfg.FromEmail {
		return nil, errors.New("email provider sender email is invalid")
	}
	if strings.ContainsAny(cfg.FromName, "\r\n") {
		return nil, errors.New("email provider sender name is invalid")
	}
	from := cfg.FromEmail
	if strings.TrimSpace(cfg.FromName) != "" {
		from = (&mail.Address{Name: cfg.FromName, Address: cfg.FromEmail}).String()
	}
	return &ResendEmailSender{
		apiKey:   cfg.APIKey,
		from:     from,
		client:   client,
		endpoint: endpoint,
	}, nil
}

// SendActivationOTP sends a plain text OTP email. The idempotency key should
// identify one OTP issuance, not a resend of a newly issued OTP.
func (s *ResendEmailSender) SendActivationOTP(ctx context.Context, recipient, otp, idempotencyKey string) error {
	if s == nil {
		return errors.New("email sender is required")
	}
	if ctx == nil {
		return errors.New("email request context is required")
	}
	address, err := mail.ParseAddress(recipient)
	if err != nil || address.Address != recipient {
		return errors.New("activation email recipient is invalid")
	}
	if len(otp) != 6 {
		return errors.New("activation OTP must contain six digits")
	}
	for _, digit := range otp {
		if digit < '0' || digit > '9' {
			return errors.New("activation OTP must contain six digits")
		}
	}
	if idempotencyKey == "" || len(idempotencyKey) > 256 || strings.ContainsAny(idempotencyKey, "\r\n") {
		return errors.New("email idempotency key is invalid")
	}

	payload, err := json.Marshal(map[string]any{
		"from":    s.from,
		"to":      []string{recipient},
		"subject": "Kode verifikasi aktivasi Mobile App KFCIS",
		"text": fmt.Sprintf(
			"Kode verifikasi aktivasi Mobile App KFCIS Anda adalah %s. Kode berlaku selama 5 menit. Jangan berikan kode ini kepada siapa pun.",
			otp,
		),
	})
	if err != nil {
		return errors.New("encode activation email request")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(payload))
	if err != nil {
		return errors.New("create activation email request")
	}
	request.Header.Set("Authorization", "Bearer "+s.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", idempotencyKey)

	response, err := s.client.Do(request)
	if err != nil {
		return errors.New("email provider request failed")
	}
	// After provider acceptance a close error cannot safely mean delivery failed.
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64*1024))
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("email provider request returned HTTP status %d", response.StatusCode)
	}
	return nil
}

var _ ActivationOTPEmailSender = (*ResendEmailSender)(nil)
var _ EmailSender = (*ResendEmailSender)(nil)

// SendPasswordReset sends a one-time reset link without recording it in logs or API responses.
func (s *ResendEmailSender) SendPasswordReset(ctx context.Context, recipient, link, idempotencyKey string) error {
	return s.sendMessage(ctx, recipient, "Tautan reset kata sandi Mobile App KFCIS", "Gunakan tautan berikut untuk mengatur ulang kata sandi Anda. Tautan berlaku selama 30 menit dan hanya dapat digunakan satu kali.\n\n"+link, idempotencyKey)
}

// SendPasswordChanged notifies the registered email after a successful password change.
func (s *ResendEmailSender) SendPasswordChanged(ctx context.Context, recipient, idempotencyKey string) error {
	return s.sendMessage(ctx, recipient, "Kata sandi Mobile App KFCIS telah diubah", "Kata sandi akun Mobile App KFCIS Anda telah diubah. Jika Anda tidak melakukan perubahan ini, segera hubungi pengurus koperasi.", idempotencyKey)
}

func (s *ResendEmailSender) sendMessage(ctx context.Context, recipient, subject, text, idempotencyKey string) error {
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
	payload, err := json.Marshal(map[string]any{"from": s.from, "to": []string{recipient}, "subject": subject, "text": text})
	if err != nil {
		return errors.New("encode email request")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(payload))
	if err != nil {
		return errors.New("create email request")
	}
	request.Header.Set("Authorization", "Bearer "+s.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", idempotencyKey)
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
