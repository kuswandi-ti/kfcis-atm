package config

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

const environmentFile = ".env"

type settings map[string]string

func (s settings) lookup(name string) (string, bool) {
	if value, exists := os.LookupEnv(name); exists {
		return value, true
	}
	value, exists := s[name]
	return value, exists
}

// Startup holds the validated configuration consumed by the application.
type Startup struct {
	Environment string
	LogLevel    slog.Level
	HTTPAddress string
	Database    DatabaseConfig
}

// LoadStartup reads the local file once and validates the resulting settings.
func LoadStartup() (Startup, error) {
	local, err := readLocalSettings()
	if err != nil {
		return Startup{}, err
	}
	environment, err := local.loadEnvironment()
	if err != nil {
		return Startup{}, fmt.Errorf("load application environment: %w", err)
	}
	logLevel, err := local.loadLogLevel(environment)
	if err != nil {
		return Startup{}, fmt.Errorf("load logging configuration: %w", err)
	}
	httpAddress, err := local.loadHTTPAddress()
	if err != nil {
		return Startup{}, fmt.Errorf("load HTTP configuration: %w", err)
	}
	database, err := local.loadDatabase()
	if err != nil {
		return Startup{}, fmt.Errorf("load database configuration: %w", err)
	}
	if err := database.Validate(); err != nil {
		return Startup{}, fmt.Errorf("validate database configuration: %w", err)
	}
	return Startup{
		Environment: environment,
		LogLevel:    logLevel,
		HTTPAddress: httpAddress,
		Database:    database,
	}, nil
}

// LoadEnvironment reads APP_ENV without inferring a default.
func LoadEnvironment() (string, error) {
	if _, set := os.LookupEnv("APP_ENV"); set {
		return settings(nil).loadEnvironment()
	}
	local, err := readLocalSettings()
	if err != nil {
		return "", err
	}
	return local.loadEnvironment()
}

func (s settings) loadEnvironment() (string, error) {
	environment, err := s.requiredString("APP_ENV")
	if err != nil {
		return "", err
	}
	switch environment {
	case "development", "production":
		return environment, nil
	default:
		return "", errors.New("APP_ENV must be development or production")
	}
}

func readLocalSettings() (settings, error) {
	file, err := os.Open(environmentFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("cannot read local .env configuration")
	}
	defer func() { _ = file.Close() }()

	values := make(settings)
	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" || strings.ContainsAny(key, " \t\x00") {
			return nil, fmt.Errorf("invalid setting in local .env at line %d", lineNumber)
		}
		if _, exists := values[key]; exists {
			return nil, fmt.Errorf("duplicate setting in local .env at line %d", lineNumber)
		}
		value = strings.TrimSpace(value)
		if strings.HasPrefix(value, "\"") || strings.HasPrefix(value, "'") {
			if len(value) < 2 || value[0] != value[len(value)-1] {
				return nil, fmt.Errorf("unclosed quoted value in local .env at line %d", lineNumber)
			}
			value = value[1 : len(value)-1]
		}
		values[key] = value
	}
	if scanner.Err() != nil {
		return nil, errors.New("cannot read local .env configuration")
	}
	return values, nil
}
