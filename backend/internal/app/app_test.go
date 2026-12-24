package app

import (
	"strings"
	"testing"
	"time"
)

func setValidEnvironment(t *testing.T) string {
	t.Helper()
	password := strings.Repeat("p", 32)
	values := map[string]string{
		"DB_HOST":                     "localhost",
		"DB_PORT":                     "1433",
		"DB_NAME":                     "test-database",
		"DB_AUTH_MODE":                "sqlserver",
		"DB_USER":                     "test-user",
		"DB_PASSWORD":                 password,
		"DB_ENCRYPT":                  "true",
		"DB_TRUST_SERVER_CERTIFICATE": "false",
		"DB_MAX_OPEN_CONNS":           "5",
		"DB_MAX_IDLE_CONNS":           "2",
		"DB_CONN_MAX_LIFETIME":        "30m",
		"DB_CONN_MAX_IDLE_TIME":       "5m",
		"DB_CONNECT_TIMEOUT":          "5s",
		"DB_QUERY_TIMEOUT":            "1s",
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
	return password
}

func TestNewWiresLoaderAndValidator(t *testing.T) {
	setValidEnvironment(t)

	application, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if application == nil {
		t.Fatal("New() returned a nil application")
	}

	cfg := application.DatabaseConfig()
	if cfg.Host != "localhost" || cfg.Port != 1433 || cfg.AuthMode != "sqlserver" {
		t.Fatalf("application received unexpected configuration: %#v", cfg)
	}
	if cfg.ConnMaxLifetime != 30*time.Minute || cfg.QueryTimeout != time.Second {
		t.Fatalf("application received unparsed duration values: %#v", cfg)
	}
}

func TestNewRejectsMissingRequiredConfiguration(t *testing.T) {
	password := setValidEnvironment(t)
	t.Setenv("DB_PASSWORD", "")

	application, err := New()
	if err == nil {
		t.Fatal("New() error = nil, want missing password error")
	}
	if application != nil {
		t.Fatal("New() returned an application for invalid configuration")
	}
	if !strings.Contains(err.Error(), "DB_PASSWORD is required") {
		t.Fatalf("New() error = %v, want missing password error", err)
	}
	if strings.Contains(err.Error(), password) {
		t.Fatal("New() error exposed the configured password")
	}
}

func TestNewRejectsSemanticallyInvalidConfiguration(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("DB_TRUST_SERVER_CERTIFICATE", "true")

	application, err := New()
	if err == nil {
		t.Fatal("New() error = nil, want TLS validation error")
	}
	if application != nil {
		t.Fatal("New() returned an application for invalid configuration")
	}
	if !strings.Contains(err.Error(), "DB_TRUST_SERVER_CERTIFICATE must be false") {
		t.Fatalf("New() error = %v, want TLS validation error", err)
	}
}
