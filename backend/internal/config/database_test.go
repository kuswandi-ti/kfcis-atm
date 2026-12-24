package config

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

func setValidDatabaseEnvironment(t *testing.T) {
	t.Helper()
	password := strings.Repeat("p", 32)
	values := map[string]string{
		"DB_HOST":               "localhost",
		"DB_PORT":               "1433",
		"DB_NAME":               "Koperasi",
		"DB_AUTH_MODE":          "test-mode",
		"DB_USER":               "test-user",
		"DB_PASSWORD":           password,
		"DB_MAX_OPEN_CONNS":     "5",
		"DB_MAX_IDLE_CONNS":     "2",
		"DB_CONN_MAX_LIFETIME":  "30m",
		"DB_CONN_MAX_IDLE_TIME": "5m",
		"DB_CONNECT_TIMEOUT":    "5s",
		"DB_QUERY_TIMEOUT":      "1s",
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func unsetEnvironment(t *testing.T, name string) {
	t.Helper()
	previous, existed := os.LookupEnv(name)
	if err := os.Unsetenv(name); err != nil {
		t.Fatalf("unset %s: %v", name, err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(name, previous)
		} else {
			_ = os.Unsetenv(name)
		}
	})
}

func TestLoadDatabaseLoadsTypedValuesAndTLSSettings(t *testing.T) {
	setValidDatabaseEnvironment(t)
	t.Setenv("DB_ENCRYPT", "true")
	t.Setenv("DB_TRUST_SERVER_CERTIFICATE", "false")

	cfg, err := LoadDatabase()
	if err != nil {
		t.Fatalf("LoadDatabase() error = %v", err)
	}
	if cfg.Host != "localhost" || cfg.Port != 1433 || cfg.Name != "Koperasi" {
		t.Fatalf("unexpected database identity: %#v", cfg)
	}
	if cfg.AuthMode != "test-mode" || cfg.User != "test-user" || cfg.Password != strings.Repeat("p", 32) {
		t.Fatal("database authentication values were not loaded")
	}
	if !cfg.Encrypt || cfg.TrustServerCertificate {
		t.Fatalf("unexpected TLS settings: encrypt=%t trust=%t", cfg.Encrypt, cfg.TrustServerCertificate)
	}
	if cfg.MaxOpenConns != 5 || cfg.MaxIdleConns != 2 {
		t.Fatalf("unexpected pool values: open=%d idle=%d", cfg.MaxOpenConns, cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime != 30*time.Minute || cfg.ConnMaxIdleTime != 5*time.Minute || cfg.ConnectTimeout != 5*time.Second || cfg.QueryTimeout != time.Second {
		t.Fatalf("unexpected timeout values: %#v", cfg)
	}
}

func TestLoadDatabaseUsesTLSDefaultsWhenUnset(t *testing.T) {
	setValidDatabaseEnvironment(t)
	unsetEnvironment(t, "DB_ENCRYPT")
	unsetEnvironment(t, "DB_TRUST_SERVER_CERTIFICATE")

	cfg, err := LoadDatabase()
	if err != nil {
		t.Fatalf("LoadDatabase() error = %v", err)
	}
	if !cfg.Encrypt || cfg.TrustServerCertificate {
		t.Fatalf("TLS defaults = encrypt %t, trust %t; want true, false", cfg.Encrypt, cfg.TrustServerCertificate)
	}
}

func TestLoadDatabaseRejectsMissingRequiredValue(t *testing.T) {
	setValidDatabaseEnvironment(t)
	t.Setenv("DB_PASSWORD", "")

	_, err := LoadDatabase()
	if err == nil || !strings.Contains(err.Error(), "DB_PASSWORD is required") {
		t.Fatalf("LoadDatabase() error = %v, want missing DB_PASSWORD error", err)
	}
	if strings.Contains(err.Error(), strings.Repeat("p", 32)) {
		t.Fatal("error exposed the configured password")
	}
}

func TestLoadDatabaseRejectsValuesThatCannotBeParsed(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
		want  string
	}{
		{name: "integer", key: "DB_PORT", value: "not-a-port", want: "DB_PORT must be an integer"},
		{name: "duration", key: "DB_CONNECT_TIMEOUT", value: "soon", want: "DB_CONNECT_TIMEOUT must be a duration"},
		{name: "boolean", key: "DB_ENCRYPT", value: "sometimes", want: "DB_ENCRYPT must be a boolean"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setValidDatabaseEnvironment(t)
			t.Setenv(test.key, test.value)

			_, err := LoadDatabase()
			if err == nil || err.Error() != test.want {
				t.Fatalf("LoadDatabase() error = %v, want %q", err, test.want)
			}
			if strings.Contains(err.Error(), test.value) {
				t.Fatalf("error exposed invalid configuration value %q", test.value)
			}
		})
	}
}

func TestDatabaseConfigFormattingAndSlogRedactValues(t *testing.T) {
	cfg := DatabaseConfig{Password: strings.Repeat("p", 32), User: strings.Repeat("u", 12)}
	formatted := fmt.Sprintf("%+v %#v", cfg, cfg)
	if strings.Contains(formatted, cfg.Password) || strings.Contains(formatted, cfg.User) {
		t.Fatal("formatted configuration exposed credential values")
	}

	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	logger.Info("configuration", "database", cfg)
	if strings.Contains(output.String(), cfg.Password) || strings.Contains(output.String(), cfg.User) {
		t.Fatal("slog output exposed credential values")
	}
}
