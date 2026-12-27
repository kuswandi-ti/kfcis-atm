package handler

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"time"
)

type healthProbe interface {
	PingContext(context.Context) error
}

// Health exposes the approved Development process and connectivity checks.
// The infrastructure probe issues no application SQL or member-data queries.
type Health struct {
	probe   healthProbe
	timeout time.Duration
}

// NewHealth receives the shared database handle through its connectivity
// interface. The composition root supplies the approved bounded timeout.
func NewHealth(probe healthProbe, timeout time.Duration) (*Health, error) {
	if probe == nil || timeout <= 0 {
		return nil, errors.New("health requires a database probe and positive timeout")
	}
	return &Health{probe: probe, timeout: timeout}, nil
}

// Live confirms that the process can handle HTTP without touching dependencies.
func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	if !allowHealthRequest(w, r) {
		return
	}
	_ = WriteSuccess(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{Status: "alive"}, nil)
}

// Ready checks current SQL connectivity, never the startup snapshot or a cache.
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	if !allowHealthRequest(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()
	err := h.probe.PingContext(ctx)
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		status, value := NewServiceUnavailableError("")
		_ = WriteFailure(w, err, status, value)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{Status: "ready"}, nil)
}

func allowHealthRequest(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "no-store")
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil || !peer.Addr().Unmap().IsLoopback() {
		retryable := false
		_ = WriteError(w, http.StatusForbidden, APIError{Code: "ACCESS_DENIED", Message: "Anda tidak memiliki izin untuk melakukan tindakan ini.", Retryable: &retryable})
		return false
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		_, value := NewInvalidRequestError("")
		_ = WriteError(w, http.StatusMethodNotAllowed, value)
		return false
	}
	return true
}
