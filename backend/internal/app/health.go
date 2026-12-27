package app

import (
	"errors"
	"net/http"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/handler"
)

// withDevelopmentHealth keeps operational checks outside authentication limits
// and audit writes. The caller wraps this router with tracing/logging/recovery.
func withDevelopmentHealth(a *App, requestTimeout time.Duration, application http.Handler) (http.Handler, error) {
	if a == nil || a.Environment() != "development" || a.Database() == nil || application == nil || requestTimeout <= 0 || a.DatabaseConfig().ConnectTimeout <= 0 {
		return nil, errors.New("health requires Development composition and positive timeouts")
	}
	timeout := min(a.DatabaseConfig().ConnectTimeout, requestTimeout)
	health, err := handler.NewHealth(a.Database(), timeout)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	// Register by path so unsupported methods receive the approved JSON 405,
	// including HEAD, rather than ServeMux's automatic GET-to-HEAD handling.
	mux.HandleFunc("/api/v1/health/live", health.Live)
	mux.HandleFunc("/api/v1/health/ready", health.Ready)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// The composition fallback is not an application route. Preserve the
		// empty pattern for failures before the owning feature router runs.
		r.Pattern = ""
		application.ServeHTTP(w, r)
	})
	return mux, nil
}
