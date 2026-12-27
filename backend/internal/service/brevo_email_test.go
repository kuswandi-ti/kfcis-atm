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

func TestBrevoEmailSenderSendsActivationOTP(t *testing.T) {
	const apiKey = "synthetic-brevo-api-key"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/smtp/email" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("api-key"); got != apiKey {
			t.Errorf("api-key = %q", got)
		}
		var body struct {
			Sender struct {
				Email string `json:"email"`
				Name  string `json:"name"`
			} `json:"sender"`
			To []struct {
				Email string `json:"email"`
			} `json:"to"`
			Text    string            `json:"textContent"`
			Headers map[string]string `json:"headers"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if body.Sender.Email != "noreply@kfcis.org" || body.Sender.Name != "Mobile App KFCIS" || len(body.To) != 1 || body.To[0].Email != "member@example.test" || !strings.Contains(body.Text, "012345") || body.Headers["IdempotencyKey"] != "otp-test-id" {
			t.Errorf("unexpected Brevo payload: %#v", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"messageId":"synthetic-id"}`)
	}))
	defer server.Close()

	sender, err := newBrevoEmailSender(config.BrevoEmailConfig{APIKey: apiKey, FromEmail: "noreply@kfcis.org", FromName: "Mobile App KFCIS", RequestTimeout: time.Second}, &http.Client{Transport: server.Client().Transport, Timeout: time.Second}, server.URL+"/smtp/email")
	if err != nil {
		t.Fatal(err)
	}
	if err = sender.SendActivationOTP(context.Background(), "member@example.test", "012345", "otp-test-id"); err != nil {
		t.Fatal(err)
	}
}

func TestBrevoEmailSenderDoesNotExposeProviderResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, "provider-secret-response")
	}))
	defer server.Close()
	sender, err := newBrevoEmailSender(config.BrevoEmailConfig{APIKey: "synthetic-key", FromEmail: "noreply@example.test"}, &http.Client{Timeout: time.Second}, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	err = sender.SendPasswordChanged(context.Background(), "member@example.test", "change-test")
	if err == nil || strings.Contains(err.Error(), "provider-secret-response") {
		t.Fatalf("unsafe error: %v", err)
	}
}

func TestNewBrevoEmailSenderRejectsInvalidConfiguration(t *testing.T) {
	valid := config.BrevoEmailConfig{APIKey: "key", FromEmail: "noreply@example.test", RequestTimeout: time.Second}
	for _, tc := range []struct {
		name string
		cfg  config.BrevoEmailConfig
	}{
		{"missing key", config.BrevoEmailConfig{FromEmail: valid.FromEmail, RequestTimeout: time.Second}},
		{"invalid sender", config.BrevoEmailConfig{APIKey: "key", FromEmail: "invalid", RequestTimeout: time.Second}},
		{"newline sender name", config.BrevoEmailConfig{APIKey: "key", FromEmail: valid.FromEmail, FromName: "bad\r\nname", RequestTimeout: time.Second}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewBrevoEmailSender(tc.cfg); err == nil {
				t.Fatal("invalid config accepted")
			}
		})
	}
}
