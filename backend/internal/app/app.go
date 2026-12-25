package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/database"
)

// App holds validated configuration for the components wired by the
// composition root.
type App struct {
	environment    string
	logLevel       slog.Level
	httpAddress    string
	databaseConfig config.DatabaseConfig
	databaseHandle *sql.DB
	databaseReady  bool
}

// New loads and validates configuration before exposing an application value
// to the entry point or later lifecycle task.
func New() (*App, error) {
	startup, err := config.LoadStartup()
	if err != nil {
		return nil, err
	}
	databaseHandle, err := database.OpenSQLServer(startup.Database)
	if err != nil {
		return nil, fmt.Errorf("open shared database handle: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), startup.Database.ConnectTimeout)
	databaseReady := databaseHandle.PingContext(ctx) == nil
	cancel()

	return &App{
		environment:    startup.Environment,
		logLevel:       startup.LogLevel,
		httpAddress:    startup.HTTPAddress,
		databaseConfig: startup.Database,
		databaseHandle: databaseHandle,
		databaseReady:  databaseReady,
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

// Database returns the shared database/sql handle owned by the application.
func (a *App) Database() *sql.DB {
	return a.databaseHandle
}

// DatabaseReadyAtStartup reports whether the bounded startup ping succeeded.
func (a *App) DatabaseReadyAtStartup() bool {
	return a.databaseReady
}

// Close releases the shared database handle owned by the application.
func (a *App) Close() error {
	return a.databaseHandle.Close()
}

// String redacts the configuration held by the application.
func (App) String() string {
	return "[application]"
}

// GoString redacts the configuration held by the application.
func (App) GoString() string {
	return "[application]"
}
