package config

import (
	"strings"
	"testing"
	"time"
)

func validDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:                   "localhost",
		Port:                   1433,
		Name:                   "test-database",
		AuthMode:               "sqlserver",
		User:                   "test-user",
		Password:               strings.Repeat("p", 32),
		Encrypt:                true,
		TrustServerCertificate: false,
		MaxOpenConns:           5,
		MaxIdleConns:           2,
		ConnMaxLifetime:        30 * time.Minute,
		ConnMaxIdleTime:        5 * time.Minute,
		ConnectTimeout:         5 * time.Second,
		QueryTimeout:           time.Second,
	}
}

func TestDatabaseConfigValidateAcceptsValidConfiguration(t *testing.T) {
	for _, trustServerCertificate := range []bool{false, true} {
		t.Run(map[bool]string{false: "validate_certificate", true: "trust_server_certificate"}[trustServerCertificate], func(t *testing.T) {
			cfg := validDatabaseConfig()
			cfg.TrustServerCertificate = trustServerCertificate
			if err := cfg.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
		})
	}
}

func TestDatabaseConfigValidateRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name string
		edit func(*DatabaseConfig)
		want string
	}{
		{name: "missing host", edit: func(c *DatabaseConfig) { c.Host = " " }, want: "DB_HOST is required"},
		{name: "port below range", edit: func(c *DatabaseConfig) { c.Port = 0 }, want: "DB_PORT must be between 1 and 65535"},
		{name: "port above range", edit: func(c *DatabaseConfig) { c.Port = 65536 }, want: "DB_PORT must be between 1 and 65535"},
		{name: "missing database", edit: func(c *DatabaseConfig) { c.Name = "" }, want: "DB_NAME is required"},
		{name: "missing auth mode", edit: func(c *DatabaseConfig) { c.AuthMode = "" }, want: "DB_AUTH_MODE is required"},
		{name: "unsupported auth mode", edit: func(c *DatabaseConfig) { c.AuthMode = "other" }, want: "DB_AUTH_MODE must be sqlserver"},
		{name: "missing username", edit: func(c *DatabaseConfig) { c.User = "" }, want: "DB_USER is required"},
		{name: "missing password", edit: func(c *DatabaseConfig) { c.Password = "" }, want: "DB_PASSWORD is required"},
		{name: "encryption disabled", edit: func(c *DatabaseConfig) { c.Encrypt = false }, want: "DB_ENCRYPT must be true"},
		{name: "zero open connections", edit: func(c *DatabaseConfig) { c.MaxOpenConns = 0 }, want: "DB_MAX_OPEN_CONNS must be greater than zero"},
		{name: "negative idle connections", edit: func(c *DatabaseConfig) { c.MaxIdleConns = -1 }, want: "DB_MAX_IDLE_CONNS must be between zero and DB_MAX_OPEN_CONNS"},
		{name: "idle exceeds open", edit: func(c *DatabaseConfig) { c.MaxIdleConns = c.MaxOpenConns + 1 }, want: "DB_MAX_IDLE_CONNS must be between zero and DB_MAX_OPEN_CONNS"},
		{name: "zero connection lifetime", edit: func(c *DatabaseConfig) { c.ConnMaxLifetime = 0 }, want: "DB_CONN_MAX_LIFETIME must be greater than zero"},
		{name: "negative idle time", edit: func(c *DatabaseConfig) { c.ConnMaxIdleTime = -time.Second }, want: "DB_CONN_MAX_IDLE_TIME must be greater than zero"},
		{name: "zero connect timeout", edit: func(c *DatabaseConfig) { c.ConnectTimeout = 0 }, want: "DB_CONNECT_TIMEOUT must be greater than zero"},
		{name: "negative query timeout", edit: func(c *DatabaseConfig) { c.QueryTimeout = -time.Second }, want: "DB_QUERY_TIMEOUT must be greater than zero"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := validDatabaseConfig()
			test.edit(&cfg)

			err := cfg.Validate()
			if err == nil || err.Error() != test.want {
				t.Fatalf("Validate() error = %v, want %q", err, test.want)
			}
			if cfg.Password != "" && strings.Contains(err.Error(), cfg.Password) {
				t.Fatal("validation error exposed the configured password")
			}
		})
	}
}
