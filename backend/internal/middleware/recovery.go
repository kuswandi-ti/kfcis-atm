package middleware

import (
	"log/slog"
	"net/http"
	"runtime"
	"strconv"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/handler"
)

// Recovery handles panics before a response starts. After a response starts,
// it aborts the connection rather than appending a misleading success/error body.
// AccessLogging should wrap Recovery to observe the final response status.
func Recovery(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response, ok := w.(*responseWriter)
		if !ok {
			response = &responseWriter{ResponseWriter: w}
		}
		defer func() {
			if value := recover(); value != nil {
				if value == http.ErrAbortHandler {
					panic(http.ErrAbortHandler)
				}
				// Do not format the panic value: even Error/String methods may
				// contain credentials. Frame names omit argument values.
				response.errorLogged = true
				logger.ErrorContext(r.Context(), "request panic", "request_id", domain.RequestID(r.Context()),
					"error", "panic", "stack", panicFrames())
				if response.status != 0 || response.hijacked {
					panic(http.ErrAbortHandler)
				}
				response.Header().Del("Content-Length")
				response.Header().Del("Content-Encoding")
				status, apiError := handler.NewInternalError("")
				_ = handler.WriteError(response, status, apiError)
			}
		}()
		next.ServeHTTP(response, r)
	})
}

func panicFrames() []string {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	var result []string
	for {
		frame, more := frames.Next()
		result = append(result, frame.Function+":"+strconv.Itoa(frame.Line))
		if !more {
			return result
		}
	}
}
