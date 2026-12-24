package app

import (
	"fmt"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
)

// App holds validated configuration for the components wired by the
// composition root.
type App struct {
	databaseConfig config.DatabaseConfig
}

// New loads and validates configuration before exposing an application value
// to the entry point or later lifecycle task.
func New() (*App, error) {
	databaseConfig, err := config.LoadDatabase()
	if err != nil {
		return nil, fmt.Errorf("load database configuration: %w", err)
	}
	if err := databaseConfig.Validate(); err != nil {
		return nil, fmt.Errorf("validate database configuration: %w", err)
	}

	return &App{databaseConfig: databaseConfig}, nil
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
