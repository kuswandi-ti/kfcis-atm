package main

import (
	"log/slog"
	"os"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/app"
)

func main() {
	if _, err := app.New(); err != nil {
		logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
		logger.Error("application initialization failed", "error", err)
		os.Exit(1)
	}
}
