package config

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestLoadResendEmailConfig(t *testing.T) {
	cfg, err := (settings{
		"RESEND_API_KEY":         "synthetic-resend-key",
		"RESEND_FROM_EMAIL":      "noreply@example.invalid",
		"RESEND_FROM_NAME":       "KFCIS Mobile App",
		"RESEND_REQUEST_TIMEOUT": "8s",
	}).loadResendEmail()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "synthetic-resend-key" || cfg.FromEmail != "noreply@example.invalid" ||
		cfg.FromName != "KFCIS Mobile App" || cfg.RequestTimeout.String() != "8s" {
		t.Fatal("Resend settings did not load as configured")
	}
}

func TestLoadResendEmailConfigRejectsInvalidSettings(t *testing.T) {
	valid := settings{
		"RESEND_API_KEY":         "synthetic-resend-key",
		"RESEND_FROM_EMAIL":      "noreply@example.invalid",
		"RESEND_REQUEST_TIMEOUT": "8s",
	}
	tests := []struct {
		name   string
		change func(settings)
	}{
		{name: "missing API key", change: func(s settings) { delete(s, "RESEND_API_KEY") }},
		{name: "invalid sender", change: func(s settings) { s["RESEND_FROM_EMAIL"] = "not an email" }},
		{name: "missing timeout", change: func(s settings) { delete(s, "RESEND_REQUEST_TIMEOUT") }},
		{name: "invalid timeout", change: func(s settings) { s["RESEND_REQUEST_TIMEOUT"] = "not-a-duration" }},
		{name: "zero timeout", change: func(s settings) { s["RESEND_REQUEST_TIMEOUT"] = "0s" }},
		{name: "newline in sender name", change: func(s settings) { s["RESEND_FROM_NAME"] = "sender\r\nBcc: attacker@example.invalid" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			settingsCopy := make(settings, len(valid))
			for key, value := range valid {
				settingsCopy[key] = value
			}
			test.change(settingsCopy)
			if _, err := settingsCopy.loadResendEmail(); err == nil {
				t.Fatal("loadResendEmail() error = nil, want error")
			}
		})
	}
}

func TestResendEmailConfigRedactsAPIKey(t *testing.T) {
	cfg := ResendEmailConfig{APIKey: strings.Repeat("r", 40)}
	formatted := fmt.Sprintf("%v %#v", cfg, cfg)
	if strings.Contains(formatted, cfg.APIKey) {
		t.Fatal("formatted config exposed Resend API key")
	}
	var output strings.Builder
	slog.New(slog.NewTextHandler(&output, nil)).Info("settings", "resend", cfg)
	if strings.Contains(output.String(), cfg.APIKey) {
		t.Fatal("slog exposed Resend API key")
	}
}
