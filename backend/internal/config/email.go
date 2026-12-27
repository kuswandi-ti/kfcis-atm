package config

import (
	"errors"
	"log/slog"
	"strings"
	"time"
)

// EmailConfig selects one transactional email provider at process startup.
type EmailConfig struct {
	Provider string
	Resend   ResendEmailConfig
	Brevo    BrevoEmailConfig
}

// BrevoEmailConfig contains Brevo API credentials and sender settings.
type BrevoEmailConfig struct {
	APIKey         string
	FromEmail      string
	FromName       string
	RequestTimeout time.Duration
}

func (EmailConfig) String() string   { return "[redacted email provider configuration]" }
func (EmailConfig) GoString() string { return "[redacted email provider configuration]" }
func (EmailConfig) LogValue() slog.Value {
	return slog.StringValue("[redacted email provider configuration]")
}

func (BrevoEmailConfig) String() string   { return "[redacted Brevo email configuration]" }
func (BrevoEmailConfig) GoString() string { return "[redacted Brevo email configuration]" }
func (BrevoEmailConfig) LogValue() slog.Value {
	return slog.StringValue("[redacted Brevo email configuration]")
}

// LoadEmailConfig loads only the selected provider's credentials and settings.
func LoadEmailConfig() (EmailConfig, error) {
	local, err := readLocalSettings()
	if err != nil {
		return EmailConfig{}, err
	}
	return local.loadEmail()
}

func (s settings) loadEmail() (EmailConfig, error) {
	provider, ok := s.lookup("EMAIL_PROVIDER")
	if !ok || strings.TrimSpace(provider) == "" {
		provider = "resend"
	}
	provider = strings.ToLower(strings.TrimSpace(provider))
	switch provider {
	case "resend":
		cfg, err := s.loadResendEmail()
		return EmailConfig{Provider: provider, Resend: cfg}, err
	case "brevo":
		cfg, err := s.loadBrevoEmail()
		return EmailConfig{Provider: provider, Brevo: cfg}, err
	default:
		return EmailConfig{}, errors.New("EMAIL_PROVIDER must be resend or brevo")
	}
}

func (s settings) loadBrevoEmail() (BrevoEmailConfig, error) {
	cfg, err := loadProviderEmail(s, "BREVO_API_KEY", "BREVO_FROM_EMAIL", "BREVO_FROM_NAME", "BREVO_REQUEST_TIMEOUT")
	if err != nil {
		return BrevoEmailConfig{}, err
	}
	return BrevoEmailConfig{APIKey: cfg.APIKey, FromEmail: cfg.FromEmail, FromName: cfg.FromName, RequestTimeout: cfg.RequestTimeout}, nil
}
