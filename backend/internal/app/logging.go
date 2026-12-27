package app

import (
	"context"
	"errors"
	"io"
	"log"
	"log/slog"
	"os"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

// NewLogger creates the shared operational JSON logger. Environment is supplied
// by validated configuration; bootstrap omits it until validation succeeds.
func NewLogger(output io.Writer, level slog.Leveler, environment string) *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level})).
		With("service", "kfcis-atm", "log_type", "operational")
	if environment != "" {
		logger = logger.With("environment", environment)
	}
	return logger
}

func selectLogger(environment string, level slog.Leveler, supplied []*slog.Logger) (*slog.Logger, error) {
	if len(supplied) > 1 || (len(supplied) == 1 && supplied[0] == nil) {
		return nil, errors.New("one non-nil logger is required")
	}
	if len(supplied) == 1 {
		return supplied[0], nil
	}
	return NewLogger(os.Stderr, level, environment), nil
}

// serverErrorWriter prevents net/http diagnostics from serializing arbitrary
// handler errors, panic payloads, peer addresses, or filesystem paths.
type serverErrorWriter struct{ logger *slog.Logger }

func (w serverErrorWriter) Write(p []byte) (int, error) {
	w.logger.Log(context.Background(), slog.LevelError, "HTTP server diagnostic", "error", "http_transport")
	return len(p), nil
}

func serverErrorLogger(logger *slog.Logger) *log.Logger {
	return log.New(serverErrorWriter{logger: logger}, "", 0)
}

// NewAuthenticationAuditSink mirrors committed metadata with a separate purpose
// attribute. Filtering this JSON output never filters the SQL audit write.
func NewAuthenticationAuditSink(output io.Writer, level slog.Leveler, environment string) domain.AuthenticationAuditSink {
	logger := slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level, ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
		if attr.Key == slog.TimeKey && attr.Value.Kind() == slog.KindTime {
			return slog.Time(attr.Key, attr.Value.Time().UTC())
		}
		return attr
	}})).With("service", "kfcis-atm", "environment", environment, "log_type", "auth_audit")
	operational := NewLogger(output, level, environment)
	return func(ctx context.Context, event domain.AuthenticationAuditEvent) {
		if !domain.ValidAuthenticationAuditMetadata(event) {
			operational.ErrorContext(ctx, "audit mirror metadata rejected", "error", "audit_metadata_invalid")
			return
		}
		attrs := []any{"audit_event_id", event.ID, "occurred_at", event.OccurredAt.UTC(), "event_type", event.Type, "outcome", event.Outcome}
		if event.FailureCategory != "" {
			attrs = append(attrs, "failure_category", event.FailureCategory)
		}
		if event.RequestID != "" {
			attrs = append(attrs, "request_id", event.RequestID)
		}
		logger.InfoContext(ctx, "authentication audit committed", attrs...)
	}
}
