package main

import (
	"log/slog"
	"os"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/app"
)

func main() {
	var logLevel slog.LevelVar
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: &logLevel})).
		With("service", "kfcis-atm", "log_type", "operational")

	application, err := app.New()
	if err != nil {
		logger.Error("application initialization failed", "error", err)
		os.Exit(1)
	}

	logLevel.Set(application.LogLevel())
	logger.Info("application configuration loaded", "environment", application.Environment())
}
