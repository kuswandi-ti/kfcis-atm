package app

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
)

func authenticationTestSettings(t *testing.T) {
	t.Helper()
	settings := map[string]string{
		"AUTH_PASSWORD_PEPPER_ACTIVE_VERSION": "1",
		"AUTH_PASSWORD_PEPPER_KEYS_JSON":      `{"1":"` + base64.RawStdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)) + `"}`,
		"AUTH_OTP_HMAC_ACTIVE_VERSION":        "1",
		"AUTH_OTP_HMAC_KEYS_JSON":             `{"1":"` + base64.RawStdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32)) + `"}`,
		"AUTH_ACTIVATION_TEMPORARY_PASSWORD":  "SyntheticSharedPassword",
		"RESEND_API_KEY":                      "synthetic-provider-key",
		"RESEND_FROM_EMAIL":                   "synthetic@example.test",
		"RESEND_FROM_NAME":                    "Synthetic Sender",
		"RESEND_REQUEST_TIMEOUT":              "1s",
	}
	for key, value := range settings {
		t.Setenv(key, value)
	}
}

func TestDevelopmentAuthenticationComposition(t *testing.T) {
	authenticationTestSettings(t)
	// A closed handle proves validation routes do not require network or SQL.
	db, err := sql.Open("sqlserver", "sqlserver://synthetic:synthetic@127.0.0.1:1?database=synthetic")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	a := &App{environment: "development", databaseHandle: db, databaseConfig: config.DatabaseConfig{ConnectTimeout: time.Second}}
	h, err := DevelopmentAuthenticationHandler(a, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"POST", "/api/v1/activations", `{}`, 422},
		{"POST", "/api/v1/sessions", `{}`, 422},
		{"GET", "/api/v1/sessions/current", "", 401},
		{"DELETE", "/api/v1/sessions/current", "", 401},
		{"GET", "/api/v1/account/devices", "", 401},
		{"DELETE", "/api/v1/account/devices/623e4567-e89b-42d3-a456-426614174000/session", "", 401},
		{"POST", "/api/v1/account/sessions/logout-others", "", 401},
		{"GET", "/api/v1/account/devices/623e4567-e89b-42d3-a456-426614174000/session-status", "", 401},
		{"POST", "/api/v1/account/password", "", 401},
		{"GET", "/not-configured", "", 404},
	} {
		t.Run(tc.path, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			r.RemoteAddr = "127.0.0.1:1234"
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("HTTP %d want %d", w.Code, tc.status)
			}
			if w.Header().Get("X-Request-ID") == "" {
				t.Fatal("authentication router omitted correlation header")
			}
		})
	}
}

func TestDevelopmentAuthenticationRejectsInvalidEnvironment(t *testing.T) {
	for _, a := range []*App{nil, {}, {environment: "production"}} {
		if _, err := DevelopmentAuthenticationHandler(a, time.Second); err == nil {
			t.Fatal("invalid application accepted")
		}
	}
}

func TestDevelopmentAuthenticationRejectsConfiguration(t *testing.T) {
	authenticationTestSettings(t)
	db, err := sql.Open("sqlserver", "sqlserver://synthetic:synthetic@127.0.0.1:1?database=synthetic")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	a := &App{environment: "development", databaseHandle: db, databaseConfig: config.DatabaseConfig{ConnectTimeout: time.Second}}
	for _, key := range []string{"AUTH_PASSWORD_PEPPER_KEYS_JSON", "AUTH_OTP_HMAC_KEYS_JSON", "RESEND_API_KEY", "AUTH_ACTIVATION_TEMPORARY_PASSWORD"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "")
			if _, err := DevelopmentAuthenticationHandler(a, time.Second); err == nil {
				t.Fatal("invalid authentication configuration accepted")
			}
		})
	}
	if _, err := DevelopmentAuthenticationHandler(a, 0); err == nil {
		t.Fatal("zero request timeout accepted")
	}
}

func TestConfiguredHTTPTimeoutValidation(t *testing.T) {
	for _, timeouts := range [][3]time.Duration{{0, time.Second, time.Second}, {time.Second, -1, time.Second}, {time.Second, time.Second, 0}} {
		if ServeHTTPConfigured(t.Context(), "127.0.0.1:0", http.NotFoundHandler(), time.Second, timeouts[0], timeouts[1], timeouts[2]) == nil {
			t.Fatal("invalid timeout accepted")
		}
	}
	ctx := t.Context()
	if ServeHTTPConfigured(ctx, "", http.NotFoundHandler(), time.Second, time.Second, time.Second, time.Second) == nil {
		t.Fatal("missing address accepted")
	}
}
