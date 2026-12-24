package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

// ServeHTTP runs an HTTP server until its context is canceled or the server
// fails. Address, handler, and shutdown timeout are supplied by the caller so
// this package does not introduce unapproved operational defaults.
func ServeHTTP(ctx context.Context, address string, handler http.Handler, shutdownTimeout time.Duration) error {
	if ctx == nil {
		return errors.New("server context is required")
	}
	if address == "" {
		return errors.New("server address is required")
	}
	if handler == nil {
		return errors.New("server handler is required")
	}
	if shutdownTimeout <= 0 {
		return errors.New("server shutdown timeout must be greater than zero")
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen for HTTP server: %w", err)
	}

	server := &http.Server{Handler: handler}
	serveErrors := make(chan error, 1)
	go func() {
		serveErrors <- server.Serve(listener)
	}()

	select {
	case err := <-serveErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP requests: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		closeErr := server.Close()
		if closeErr != nil {
			return fmt.Errorf("gracefully shut down HTTP server: %w (force close: %v)", err, closeErr)
		}
		return fmt.Errorf("gracefully shut down HTTP server: %w", err)
	}

	if err := <-serveErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP requests: %w", err)
	}
	return nil
}
