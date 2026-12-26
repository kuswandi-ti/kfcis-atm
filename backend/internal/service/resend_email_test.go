package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
)

func TestResendEmailSenderSendsActivationOTP(t *testing.T) {
	const apiKey = "synthetic-resend-api-key"
	var gotRequest resendEmailRequestTest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/emails" {
			t.Errorf("request = %s %s, want POST /emails", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+apiKey {
			t.Errorf("Authorization = %q, want configured bearer key", got)
		}
		if got := r.Header.Get("Idempotency-Key"); got != "otp-test-id" {
			t.Errorf("Idempotency-Key = %q, want otp-test-id", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotRequest); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, "{\"id\":\"email-id\"}")
	}))
	defer server.Close()

	sender, err := newResendEmailSender(config.ResendEmailConfig{
		APIKey:         apiKey,
		FromEmail:      "noreply@example.invalid",
		FromName:       "KFCIS Mobile App",
		RequestTimeout: time.Second,
	}, &http.Client{Transport: server.Client().Transport, Timeout: time.Second}, server.URL+"/emails")
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.SendActivationOTP(context.Background(), "member@example.invalid", "012345", "otp-test-id"); err != nil {
		t.Fatalf("SendActivationOTP() error = %v", err)
	}
	if gotRequest.From != "\"KFCIS Mobile App\" <noreply@example.invalid>" {
		t.Errorf("from = %q", gotRequest.From)
	}
	if len(gotRequest.To) != 1 || gotRequest.To[0] != "member@example.invalid" {
		t.Errorf("to = %#v", gotRequest.To)
	}
	if gotRequest.Subject == "" || !strings.Contains(gotRequest.Text, "012345") {
		t.Error("activation email did not contain the expected subject and synthetic OTP")
	}
}

func TestResendEmailSenderDoesNotExposeProviderResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, "provider-secret-response")
	}))
	defer server.Close()

	sender, err := newResendEmailSender(config.ResendEmailConfig{
		APIKey:         "synthetic-key",
		FromEmail:      "noreply@example.invalid",
		RequestTimeout: time.Second,
	}, &http.Client{Transport: server.Client().Transport, Timeout: time.Second}, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	err = sender.SendActivationOTP(context.Background(), "member@example.invalid", "012345", "otp-test-id")
	if err == nil || strings.Contains(err.Error(), "provider-secret-response") {
		t.Fatalf("SendActivationOTP() error = %v, want safe provider status error", err)
	}
}

func TestResendEmailSenderRejectsInvalidInputs(t *testing.T) {
	sender, err := newResendEmailSender(config.ResendEmailConfig{
		APIKey:         "synthetic-key",
		FromEmail:      "noreply@example.invalid",
		RequestTimeout: time.Second,
	}, &http.Client{Timeout: time.Second}, resendEmailsEndpoint)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		recipient string
		otp       string
		key       string
	}{
		{name: "invalid recipient", recipient: "not-email", otp: "012345", key: "otp-id"},
		{name: "short OTP", recipient: "member@example.invalid", otp: "12345", key: "otp-id"},
		{name: "non-numeric OTP", recipient: "member@example.invalid", otp: "12a345", key: "otp-id"},
		{name: "empty idempotency key", recipient: "member@example.invalid", otp: "012345"},
		{name: "newline idempotency key", recipient: "member@example.invalid", otp: "012345", key: "otp\r\ninvalid"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := sender.SendActivationOTP(context.Background(), test.recipient, test.otp, test.key)
			if err == nil {
				t.Fatal("SendActivationOTP() error = nil, want error")
			}
		})
	}
	if err := sender.SendActivationOTP(nil, "member@example.invalid", "012345", "otp-id"); err == nil { //nolint:staticcheck // Verify rejection of a nil context.
		t.Fatal("SendActivationOTP(nil context) error = nil, want error")
	}
}

func TestNewResendEmailSenderRequiresPositiveTimeout(t *testing.T) {
	if _, err := newResendEmailSender(config.ResendEmailConfig{
		APIKey:    "synthetic-key",
		FromEmail: "noreply@example.invalid",
	}, &http.Client{}, resendEmailsEndpoint); err == nil {
		t.Fatal("newResendEmailSender() error = nil, want timeout error")
	}
}

type resendEmailRequestTest struct {
	From    string
	To      []string
	Subject string
	Text    string
}
