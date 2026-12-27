package config

import (
	"errors"
	"log/slog"
	"net/mail"
	"strings"
	"time"
)

// ResendEmailConfig contains environment-specific sender credentials and
// request timeout. Formatting and slog output redact the API key.
type ResendEmailConfig struct {
	APIKey         string
	FromEmail      string
	FromName       string
	RequestTimeout time.Duration
}

// LoadResendEmailConfig reads the provider configuration from the local
// development .env file or process environment.
func LoadResendEmailConfig() (ResendEmailConfig, error) {
	local, err := readLocalSettings()
	if err != nil {
		return ResendEmailConfig{}, err
	}
	return local.loadResendEmail()
}

func (s settings) loadResendEmail() (ResendEmailConfig, error) {
	return loadProviderEmail(s, "RESEND_API_KEY", "RESEND_FROM_EMAIL", "RESEND_FROM_NAME", "RESEND_REQUEST_TIMEOUT")
}

func loadProviderEmail(s settings, apiKeyName, fromEmailName, fromNameName, timeoutName string) (ResendEmailConfig, error) {
	var cfg ResendEmailConfig
	var err error
	if cfg.APIKey, err = s.requiredSecret(apiKeyName); err != nil {
		return ResendEmailConfig{}, err
	}
	if cfg.FromEmail, err = s.requiredString(fromEmailName); err != nil {
		return ResendEmailConfig{}, err
	}
	if cfg.FromName, _ = s.lookup(fromNameName); strings.ContainsAny(cfg.FromName, "\r\n") {
		return ResendEmailConfig{}, errors.New(fromNameName + " contains invalid characters")
	}
	if cfg.RequestTimeout, err = s.requiredDuration(timeoutName); err != nil {
		return ResendEmailConfig{}, err
	}
	if cfg.RequestTimeout <= 0 {
		return ResendEmailConfig{}, errors.New(timeoutName + " must be greater than zero")
	}
	address, err := mail.ParseAddress(cfg.FromEmail)
	if err != nil || address.Address != cfg.FromEmail || strings.ContainsAny(cfg.FromEmail, "\r\n") {
		return ResendEmailConfig{}, errors.New(fromEmailName + " must be a valid email address")
	}
	return cfg, nil
}

func (ResendEmailConfig) String() string {
	return "[redacted Resend email configuration]"
}

func (ResendEmailConfig) GoString() string {
	return "[redacted Resend email configuration]"
}

func (ResendEmailConfig) LogValue() slog.Value {
	return slog.StringValue("[redacted Resend email configuration]")
}
