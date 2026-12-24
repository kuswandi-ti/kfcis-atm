package config

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

// DatabaseConfig contains values loaded from the approved environment
// variables. Its formatting and slog representation deliberately redact it.
type DatabaseConfig struct {
	Host                   string
	Port                   int
	Name                   string
	AuthMode               string
	User                   string
	Password               string
	Encrypt                bool
	TrustServerCertificate bool
	MaxOpenConns           int
	MaxIdleConns           int
	ConnMaxLifetime        time.Duration
	ConnMaxIdleTime        time.Duration
	ConnectTimeout         time.Duration
	QueryTimeout           time.Duration
}

// LoadDatabase reads the database configuration from environment variables.
// Values without an approved default are required and must be supplied by the
// environment. Semantic and cross-field validation belongs to BE-01-05.
func LoadDatabase() (DatabaseConfig, error) {
	return settings(nil).loadDatabase()
}

func (s settings) loadDatabase() (DatabaseConfig, error) {
	var cfg DatabaseConfig
	var err error

	if cfg.Host, err = s.requiredString("DB_HOST"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.Port, err = s.requiredInt("DB_PORT"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.Name, err = s.requiredString("DB_NAME"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.AuthMode, err = s.requiredString("DB_AUTH_MODE"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.User, err = s.requiredString("DB_USER"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.Password, err = s.requiredSecret("DB_PASSWORD"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.Encrypt, err = s.optionalBool("DB_ENCRYPT", true); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.TrustServerCertificate, err = s.optionalBool("DB_TRUST_SERVER_CERTIFICATE", false); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.MaxOpenConns, err = s.requiredInt("DB_MAX_OPEN_CONNS"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.MaxIdleConns, err = s.requiredInt("DB_MAX_IDLE_CONNS"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.ConnMaxLifetime, err = s.requiredDuration("DB_CONN_MAX_LIFETIME"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.ConnMaxIdleTime, err = s.requiredDuration("DB_CONN_MAX_IDLE_TIME"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.ConnectTimeout, err = s.requiredDuration("DB_CONNECT_TIMEOUT"); err != nil {
		return DatabaseConfig{}, err
	}
	if cfg.QueryTimeout, err = s.requiredDuration("DB_QUERY_TIMEOUT"); err != nil {
		return DatabaseConfig{}, err
	}

	return cfg, nil
}

// String prevents accidental credential disclosure through formatted logs.
func (DatabaseConfig) String() string {
	return "[redacted database configuration]"
}

// GoString prevents accidental credential disclosure through %#v formatting.
func (DatabaseConfig) GoString() string {
	return "[redacted database configuration]"
}

// LogValue prevents slog from serializing configuration fields, including
// credentials, when the whole value is passed to a logger.
func (DatabaseConfig) LogValue() slog.Value {
	return slog.StringValue("[redacted database configuration]")
}

func (s settings) requiredString(name string) (string, error) {
	value, ok := s.lookup(name)
	if !ok || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return strings.TrimSpace(value), nil
}

func (s settings) requiredSecret(name string) (string, error) {
	value, ok := s.lookup(name)
	if !ok || value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

func (s settings) requiredInt(name string) (int, error) {
	value, err := s.requiredString(name)
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return parsed, nil
}

func (s settings) requiredDuration(name string) (time.Duration, error) {
	value, err := s.requiredString(name)
	if err != nil {
		return 0, err
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration", name)
	}
	return parsed, nil
}

func (s settings) optionalBool(name string, defaultValue bool) (bool, error) {
	value, ok := s.lookup(name)
	if !ok {
		return defaultValue, nil
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", name)
	}
	return parsed, nil
}
