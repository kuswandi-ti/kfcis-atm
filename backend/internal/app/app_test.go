package app

import (
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

func setValidEnvironment(t *testing.T) string {
	t.Helper()
	password := strings.Repeat("p", 32)
	values := map[string]string{
		"APP_ENV":                     "development",
		"HTTP_HOST":                   "::1",
		"HTTP_PORT":                   "8090",
		"LOG_LEVEL":                   "WARN",
		"DB_HOST":                     "localhost",
		"DB_PORT":                     "1",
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

func newApplication(t *testing.T) (*App, error) {
	t.Helper()
	application, err := New()
	if application != nil {
		t.Cleanup(func() {
			if err := application.Close(); err != nil {
				t.Errorf("close application database handle: %v", err)
			}
		})
	}
	return application, err
}

func TestNewWiresLoaderAndValidator(t *testing.T) {
	setValidEnvironment(t)

	application, err := newApplication(t)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if application == nil {
		t.Fatal("New() returned a nil application")
	}
	if application.Environment() != "development" {
		t.Fatalf("New() environment = %q, want development", application.Environment())
	}
	if application.LogLevel() != slog.LevelWarn {
		t.Fatalf("New() log level = %s, want WARN", application.LogLevel())
	}
	if application.HTTPAddress() != "[::1]:8090" {
		t.Fatalf("New() HTTP address = %q, want [::1]:8090", application.HTTPAddress())
	}

	cfg := application.DatabaseConfig()
	if cfg.Host != "localhost" || cfg.Port != 1 || cfg.AuthMode != "sqlserver" {
		t.Fatalf("application received unexpected configuration: %#v", cfg)
	}
	if application.DatabaseReadyAtStartup() {
		t.Fatal("application reported the unavailable test database ready at startup")
	}
	if cfg.ConnMaxLifetime != 30*time.Minute || cfg.QueryTimeout != time.Second {
		t.Fatalf("application received unparsed duration values: %#v", cfg)
	}
}

func TestApplicationOwnsAndClosesSharedDatabaseHandle(t *testing.T) {
	setValidEnvironment(t)
	application, err := newApplication(t)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	handle := application.Database()
	if handle == nil {
		t.Fatal("Database() returned a nil shared handle")
	}
	if application.Database() != handle {
		t.Fatal("Database() returned different handles for the same application")
	}
	if got := handle.Stats().MaxOpenConnections; got != 5 {
		t.Fatalf("shared handle max open connections = %d, want 5", got)
	}

	if err := application.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := handle.Ping(); err == nil {
		t.Fatal("shared database handle remained usable after Close()")
	}
}

func TestNewKeepsApplicationAvailableWhenDatabaseIsUnavailable(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "1")
	t.Setenv("DB_CONNECT_TIMEOUT", "100ms")

	application, err := newApplication(t)
	if err != nil {
		t.Fatalf("New() error = %v, want application to remain available", err)
	}
	if application == nil {
		t.Fatal("New() returned a nil application while the database was unavailable")
	}
	if application.Database() == nil {
		t.Fatal("New() did not retain the shared handle for later database recovery")
	}
	if application.DatabaseReadyAtStartup() {
		t.Fatal("application reported the unavailable database ready at startup")
	}
}

func TestNewAcceptsProductionEnvironment(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("APP_ENV", "production")

	application, err := newApplication(t)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if application.Environment() != "production" {
		t.Fatalf("New() environment = %q, want production", application.Environment())
	}
}

func TestNewLoadsLocalEnvWithProcessOverrides(t *testing.T) {
	t.Chdir(t.TempDir())
	local := `APP_ENV=development
HTTP_HOST=::1
HTTP_PORT=8090
LOG_LEVEL=DEBUG
DB_HOST=file-db.example.invalid
DB_PORT=15433
DB_NAME=fixture
DB_AUTH_MODE=sqlserver
DB_USER=fixture-user
DB_PASSWORD=' synthetic #= password '
DB_MAX_OPEN_CONNS=5
DB_MAX_IDLE_CONNS=2
DB_CONN_MAX_LIFETIME=30m
DB_CONN_MAX_IDLE_TIME=5m
DB_CONNECT_TIMEOUT=5s
DB_QUERY_TIMEOUT=1s
`
	for line := range strings.Lines(local) {
		key, _, _ := strings.Cut(line, "=")
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "1")
	if err := os.WriteFile(".env", []byte(local), 0600); err != nil {
		t.Fatal(err)
	}

	application, err := newApplication(t)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if application.Environment() != "development" || application.LogLevel() != slog.LevelDebug || application.HTTPAddress() != "[::1]:8090" {
		t.Fatal("New() did not apply the local runtime settings")
	}
	database := application.DatabaseConfig()
	if database.Host != "localhost" || database.Port != 1 || database.Name != "fixture" {
		t.Fatal("New() did not use process settings over local database settings")
	}
	if database.Password != " synthetic #= password " || !database.Encrypt || database.TrustServerCertificate {
		t.Fatal("New() did not preserve the local password or apply TLS defaults")
	}
	if _, exists := os.LookupEnv("DB_PASSWORD"); exists {
		t.Fatal("New() exported the local password to the process environment")
	}

	t.Setenv("DB_HOST", "")
	if _, err := newApplication(t); err == nil || err.Error() != "load database configuration: DB_HOST is required" {
		t.Fatalf("New() error = %v, want rejection of explicitly empty DB_HOST", err)
	}
}

func TestNewRejectsInvalidEnvironment(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "empty", want: "load application environment: APP_ENV is required"},
		{name: "blank", value: "  ", want: "load application environment: APP_ENV is required"},
		{name: "unsupported", value: "staging", want: "load application environment: APP_ENV must be development or production"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setValidEnvironment(t)
			t.Setenv("APP_ENV", test.value)

			application, err := newApplication(t)
			if application != nil || err == nil || err.Error() != test.want {
				t.Fatalf("New() = (%v, %v), want nil application and error %q", application, err, test.want)
			}
		})
	}
}

func TestNewRejectsInvalidHTTPPort(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("HTTP_PORT", "65536")

	application, err := newApplication(t)
	const want = "load HTTP configuration: HTTP_PORT must be an integer between 1 and 65535"
	if application != nil || err == nil || err.Error() != want {
		t.Fatalf("New() = (%v, %v), want nil application and error %q", application, err, want)
	}
}

func TestNewRejectsDebugLoggingInProduction(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("LOG_LEVEL", "DEBUG")

	application, err := newApplication(t)
	const want = "load logging configuration: LOG_LEVEL DEBUG is only allowed in development"
	if application != nil || err == nil || err.Error() != want {
		t.Fatalf("New() = (%v, %v), want nil application and error %q", application, err, want)
	}
}

func TestNewRejectsNonLoopbackHTTPHost(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("HTTP_HOST", "0.0.0.0")

	application, err := newApplication(t)
	const want = "load HTTP configuration: HTTP_HOST must be a loopback IP address without a zone"
	if application != nil || err == nil || err.Error() != want {
		t.Fatalf("New() = (%v, %v), want nil application and error %q", application, err, want)
	}
}

func TestNewRejectsMissingRequiredConfiguration(t *testing.T) {
	password := setValidEnvironment(t)
	t.Setenv("DB_PASSWORD", "")

	application, err := newApplication(t)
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

func TestNewAcceptsTrustServerCertificateSetting(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("DB_TRUST_SERVER_CERTIFICATE", "true")

	application, err := newApplication(t)
	if err != nil {
		t.Fatalf("New() error = %v, want trust-server-certificate setting accepted", err)
	}
	if application == nil {
		t.Fatal("New() returned a nil application for valid configuration")
	}
	if !application.DatabaseConfig().TrustServerCertificate {
		t.Fatal("New() did not preserve the trust-server-certificate setting")
	}
}
