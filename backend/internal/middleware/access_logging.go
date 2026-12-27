// Package middleware implements cross-cutting HTTP logging and recovery.
package middleware

import (
	"bufio"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

// AccessLogging records request metadata without inspecting bodies, credentials,
// URLs, query strings, or peer addresses. RequestID must wrap this middleware.
func AccessLogging(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		response := &responseWriter{ResponseWriter: w}
		completed := false
		defer func() {
			status := response.status
			if status == 0 && completed && !response.hijacked {
				status = http.StatusOK
			}
			// Pattern is assigned by the server router, never copied from the URL.
			path := r.Pattern
			if _, suffix, found := strings.Cut(path, " "); found {
				path = suffix
			}
			requestLogger := logger.With("request_id", domain.RequestID(r.Context()))
			if response.code == "" && (status >= 500 || response.category != "") {
				response.code = "INTERNAL_ERROR"
			}
			if response.code != "" && !response.errorLogged {
				level := slog.LevelWarn
				if status >= 500 || response.category != "" {
					level = slog.LevelError
				}
				attrs := []any{"status", status, "code", response.code}
				if response.category != "" {
					attrs = append(attrs, "error", response.category)
				}
				requestLogger.Log(r.Context(), level, "request failed", attrs...)
			}
			requestLogger.InfoContext(r.Context(), "request completed", "method", safeMethod(r.Method),
				"path", path, "status", status, "duration", time.Since(started).String(), "completed", completed && !response.hijacked && !response.writeFailed)
		}()
		next.ServeHTTP(response, r)
		completed = true
	})
}

func safeMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
		http.MethodHead, http.MethodOptions, http.MethodConnect, http.MethodTrace:
		return method
	default:
		return "OTHER"
	}
}

type responseWriter struct {
	http.ResponseWriter
	status      int
	code        string
	category    string
	errorLogged bool
	hijacked    bool
	writeFailed bool
}

func (w *responseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *responseWriter) WriteHeader(status int) {
	if w.status != 0 || w.hijacked {
		return
	}
	w.ResponseWriter.WriteHeader(status)
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.status = status
	}
}

func (w *responseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(p)
	if err != nil {
		w.code, w.category = "INTERNAL_ERROR", "response_write"
		w.writeFailed = true
	}
	return n, err
}

func (w *responseWriter) FlushError() error {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	err := http.NewResponseController(w.ResponseWriter).Flush()
	if err != nil {
		w.code, w.category = "INTERNAL_ERROR", "response_write"
		w.writeFailed = true
	}
	return err
}

func (w *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buffer, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.hijacked = true
	}
	return conn, buffer, err
}

// RecordAPIError is consumed by the transport boundary through a narrow
// interface so handler code does not depend on middleware.
func (w *responseWriter) RecordAPIError(code string) {
	switch code {
	case "INVALID_REQUEST", "VALIDATION_ERROR", "INVALID_CREDENTIALS", "SESSION_EXPIRED", "SESSION_INVALID",
		"ACCESS_DENIED", "MEMBER_INACTIVE", "DEVICE_LIMIT_EXCEEDED", "RESOURCE_NOT_FOUND", "RATE_LIMIT_EXCEEDED",
		"SERVICE_CLOSED", "SERVICE_UNAVAILABLE", "INTERNAL_ERROR", "DATABASE_ERROR", "UPSTREAM_TIMEOUT":
		w.code = code
	default:
		w.code = "INTERNAL_ERROR"
	}
}

// RecordFailureCategory accepts only transport-selected categories, never raw
// error text. Unknown values cannot introduce sensitive data into the log.
func (w *responseWriter) RecordFailureCategory(category string) {
	switch category {
	case "database", "timeout", "canceled", "technical", "response_encode":
		w.category = category
	default:
		w.category = "technical"
	}
}
