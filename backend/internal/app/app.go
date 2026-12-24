package app

import (
	"fmt"
	"log/slog"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
)

// App holds validated configuration for the components wired by the
// composition root.
type App struct {
	environment    string
	logLevel       slog.Level
	httpAddress    string
	databaseConfig config.DatabaseConfig
}

// New loads and validates configuration before exposing an application value
// to the entry point or later lifecycle task.
func New() (*App, error) {
	environment, err := config.LoadEnvironment()
	if err != nil {
		return nil, fmt.Errorf("load application environment: %w", err)
	}

	logLevel, err := config.LoadLogLevel(environment)
	if err != nil {
		return nil, fmt.Errorf("load logging configuration: %w", err)
	}

	httpAddress, err := config.LoadHTTPAddress()
	if err != nil {
		return nil, fmt.Errorf("load HTTP configuration: %w", err)
	}

	databaseConfig, err := config.LoadDatabase()
	if err != nil {
		return nil, fmt.Errorf("load database configuration: %w", err)
	}
	if err := databaseConfig.Validate(); err != nil {
		return nil, fmt.Errorf("validate database configuration: %w", err)
	}

	return &App{
		environment:    environment,
		logLevel:       logLevel,
		httpAddress:    httpAddress,
		databaseConfig: databaseConfig,
	}, nil
}

// Environment returns the validated deployment environment.
func (a *App) Environment() string {
	return a.environment
}

// LogLevel returns the validated minimum level for the application logger.
func (a *App) LogLevel() slog.Level {
	return a.logLevel
}

// HTTPAddress returns the validated loopback address for the HTTP server.
func (a *App) HTTPAddress() string {
	return a.httpAddress
}

// DatabaseConfig returns the validated configuration for future consumers.
func (a *App) DatabaseConfig() config.DatabaseConfig {
	return a.databaseConfig
}

// String redacts the configuration held by the application.
func (App) String() string {
	return "[application]"
}

// GoString redacts the configuration held by the application.
func (App) GoString() string {
	return "[application]"
}
