package config

import (
	"log/slog"
	"testing"
)

func TestLoadLogLevelDefaultsToInfo(t *testing.T) {
	unsetEnvironment(t, "LOG_LEVEL")

	for _, environment := range []string{"development", "production"} {
		level, err := LoadLogLevel(environment)
		if err != nil || level != slog.LevelInfo {
			t.Errorf("LoadLogLevel(%q) = (%s, %v), want INFO and no error", environment, level, err)
		}
	}
}

func TestLoadLogLevelAcceptsSupportedValues(t *testing.T) {
	tests := []struct {
		environment string
		value       string
		want        slog.Level
	}{
		{environment: "development", value: "DEBUG", want: slog.LevelDebug},
		{environment: "development", value: "INFO", want: slog.LevelInfo},
		{environment: "development", value: "WARN", want: slog.LevelWarn},
		{environment: "development", value: "ERROR", want: slog.LevelError},
		{environment: "production", value: "INFO", want: slog.LevelInfo},
		{environment: "production", value: "WARN", want: slog.LevelWarn},
		{environment: "production", value: "ERROR", want: slog.LevelError},
	}
	for _, test := range tests {
		t.Run(test.environment+"/"+test.value, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", test.value)

			level, err := LoadLogLevel(test.environment)
			if err != nil || level != test.want {
				t.Fatalf("LoadLogLevel(%q) = (%s, %v), want %s and no error", test.environment, level, err, test.want)
			}
		})
	}
}

func TestLoadLogLevelRejectsInvalidValues(t *testing.T) {
	const invalid = "LOG_LEVEL must be DEBUG, INFO, WARN, or ERROR"
	tests := []struct {
		name        string
		environment string
		value       string
		want        string
	}{
		{name: "empty", environment: "development", want: invalid},
		{name: "blank", environment: "development", value: "  ", want: invalid},
		{name: "unsupported", environment: "development", value: "TRACE", want: invalid},
		{name: "numeric suffix", environment: "development", value: "INFO+1", want: invalid},
		{name: "debug in production", environment: "production", value: "DEBUG", want: "LOG_LEVEL DEBUG is only allowed in development"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", test.value)

			_, err := LoadLogLevel(test.environment)
			if err == nil || err.Error() != test.want {
				t.Fatalf("LoadLogLevel(%q) error = %v, want %q", test.environment, err, test.want)
			}
		})
	}
}
