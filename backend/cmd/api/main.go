package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/app"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/database"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/repository"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

func main() {
	var logLevel slog.LevelVar
	logger := app.NewLogger(os.Stderr, &logLevel, "")

	if err := run(logger, &logLevel); err != nil {
		logger.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger, logLevel *slog.LevelVar) error {
	application, err := app.New()
	if err != nil {
		return errors.New("application initialization failed")
	}
	logger = logger.With("environment", application.Environment())
	defer func() {
		if err := application.Close(); err != nil {
			logger.Error("application database handle close failed")
		}
	}()

	logLevel.Set(application.LogLevel())
	auditSink := app.NewAuthenticationAuditSink(os.Stderr, logLevel, application.Environment())
	if !application.DatabaseReadyAtStartup() {
		return errors.New("development database unavailable at startup")
	}
	checkCtx, cancel := context.WithTimeout(context.Background(), application.DatabaseConfig().ConnectTimeout)
	err = database.RequireNonAdmin(checkCtx, application.Database())
	cancel()
	if err != nil {
		if application.Environment() == "development" && errors.Is(err, database.ErrAdministrativePrincipal) {
			logger.Warn("owner-approved development exception: database principal is administrative and audit permissions are not append-only")
		} else {
			return err
		}
	}
	cfg, err := config.LoadAuthenticationHTTPConfig()
	if err != nil {
		return errors.New("authentication HTTP configuration invalid")
	}
	router, err := app.DevelopmentAuthenticationHandlerWithAudit(application, cfg.RequestTimeout, auditSink, logger)
	if err != nil {
		return errors.New("authentication configuration invalid")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	interval, err := config.LoadOTPRetentionInterval()
	if err != nil {
		return errors.New("OTP retention configuration invalid")
	}
	retentionRepository, err := repository.NewOTPRetentionRepository(application.Database(), auditSink)
	if err != nil {
		return errors.New("OTP retention repository unavailable")
	}
	retention, err := service.NewOTPRetention(retentionRepository, application.DatabaseConfig().QueryTimeout)
	if err != nil {
		return errors.New("OTP retention unavailable")
	}
	maintenanceDone := make(chan error, 1)
	go func() {
		err := retention.Run(ctx, interval)
		maintenanceDone <- err
		if err != nil {
			stop()
		}
	}()
	logger.Info("development authentication listener starting", "address", application.HTTPAddress())
	err = app.ServeHTTPConfigured(ctx, application.HTTPAddress(), router, cfg.ShutdownTimeout, cfg.RequestTimeout, cfg.ReadHeaderTimeout, cfg.IdleTimeout, logger)
	stop()
	maintenanceErr := <-maintenanceDone
	if maintenanceErr != nil {
		return errors.New("OTP retention maintenance stopped unexpectedly")
	}
	if err != nil {
		return errors.New("authentication listener stopped unexpectedly")
	}
	return nil
}
