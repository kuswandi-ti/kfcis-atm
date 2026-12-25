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
	defer func() {
		if err := application.Close(); err != nil {
			logger.Error("application database handle close failed")
		}
	}()

	logLevel.Set(application.LogLevel())
	if !application.DatabaseReadyAtStartup() {
		logger.Warn("database unavailable at startup; database-dependent operations may fail")
	}
	logger.Info("application configuration loaded", "environment", application.Environment())
}
