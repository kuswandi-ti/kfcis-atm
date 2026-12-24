package app

import (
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
	startup, err := config.LoadStartup()
	if err != nil {
		return nil, err
	}

	return &App{
		environment:    startup.Environment,
		logLevel:       startup.LogLevel,
		httpAddress:    startup.HTTPAddress,
		databaseConfig: startup.Database,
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
