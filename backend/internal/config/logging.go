package config

import (
	"errors"
	"log/slog"
	"strings"
)

// LoadLogLevel reads the minimum log level for the validated environment.
func LoadLogLevel(environment string) (slog.Level, error) {
	return settings(nil).loadLogLevel(environment)
}

func (s settings) loadLogLevel(environment string) (slog.Level, error) {
	value, ok := s.lookup("LOG_LEVEL")
	if !ok {
		return slog.LevelInfo, nil
	}

	switch strings.TrimSpace(value) {
	case "DEBUG":
		if environment != "development" {
			return 0, errors.New("LOG_LEVEL DEBUG is only allowed in development")
		}
		return slog.LevelDebug, nil
	case "INFO":
		return slog.LevelInfo, nil
	case "WARN":
		return slog.LevelWarn, nil
	case "ERROR":
		return slog.LevelError, nil
	default:
		return 0, errors.New("LOG_LEVEL must be DEBUG, INFO, WARN, or ERROR")
	}
}
