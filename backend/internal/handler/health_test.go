package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type healthProbeFunc func(context.Context) error

func (f healthProbeFunc) PingContext(ctx context.Context) error { return f(ctx) }

func healthRequest(method string) *http.Request {
	r := httptest.NewRequest(method, "/api/v1/health/ready", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	return r
}

func newTestHealth(t *testing.T, probe healthProbeFunc, timeout time.Duration) *Health {
	t.Helper()
	h, err := NewHealth(probe, timeout)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHealthLiveNeverCallsDatabase(t *testing.T) {
	h := newTestHealth(t, func(context.Context) error { t.Fatal("liveness contacted database"); return nil }, time.Second)
	w := httptest.NewRecorder()
	h.Live(w, healthRequest(http.MethodGet))
	if w.Code != 200 || w.Body.String() != "{\"data\":{\"status\":\"alive\"}}\n" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("liveness contract not met")
	}
}

func TestHealthReadinessChecksEveryRequestWithoutRetryOrCache(t *testing.T) {
	calls := 0
	h := newTestHealth(t, func(context.Context) error {
		calls++
		if calls == 1 {
			return errors.New("private-server-dsn-credential")
		}
		return nil
	}, time.Second)
	for _, want := range []int{503, 200, 200} {
		w := httptest.NewRecorder()
		h.Ready(w, healthRequest(http.MethodGet))
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "private-server-dsn-credential") {
			t.Fatal("readiness used stale state or exposed a diagnostic")
		}
		if want == 200 && w.Body.String() != "{\"data\":{\"status\":\"ready\"}}\n" {
			t.Fatal("readiness success shape differs")
		}
		if want == 503 && !strings.Contains(w.Body.String(), `"code":"SERVICE_UNAVAILABLE"`) {
			t.Fatal("wrong readiness error code")
		}
	}
	if calls != 3 {
		t.Fatal("readiness retried or skipped a live probe")
	}
}

func TestHealthReadinessTimeoutAndRequestCancellation(t *testing.T) {
	for _, canceled := range []bool{false, true} {
		r := healthRequest(http.MethodGet)
		if canceled {
			ctx, cancel := context.WithCancel(r.Context())
			cancel()
			r = r.WithContext(ctx)
		}
		var received error
		h := newTestHealth(t, func(ctx context.Context) error {
			<-ctx.Done()
			received = ctx.Err()
			return received
		}, 5*time.Millisecond)
		w := httptest.NewRecorder()
		h.Ready(w, r)
		want := context.DeadlineExceeded
		if canceled {
			want = context.Canceled
		}
		if !errors.Is(received, want) || w.Code != 503 {
			t.Fatal("probe did not honor timeout/cancellation")
		}
	}
}

func TestHealthCannotReportReadyAfterProbeDeadline(t *testing.T) {
	h := newTestHealth(t, func(ctx context.Context) error { <-ctx.Done(); return nil }, 5*time.Millisecond)
	w := httptest.NewRecorder()
	h.Ready(w, healthRequest(http.MethodGet))
	if w.Code != 503 {
		t.Fatal("probe success after deadline became a healthy response")
	}
}

func TestHealthPreservesEarlierRequestDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	want, _ := ctx.Deadline()
	h := newTestHealth(t, func(probeCtx context.Context) error {
		if deadline, ok := probeCtx.Deadline(); !ok || !deadline.Equal(want) {
			t.Fatal("request deadline was extended")
		}
		return nil
	}, time.Hour)
	w := httptest.NewRecorder()
	h.Ready(w, healthRequest(http.MethodGet).WithContext(ctx))
	if w.Code != 200 {
		t.Fatal("valid probe rejected")
	}
}

func TestHealthChecksPeerAndMethodBeforeProbe(t *testing.T) {
	h := newTestHealth(t, func(context.Context) error { t.Fatal("rejected request contacted database"); return nil }, time.Second)
	for _, tc := range []struct {
		method, peer string
		status       int
		code         string
	}{
		{"GET", "192.0.2.1:8080", 403, "ACCESS_DENIED"},
		{"GET", "[2001:db8::1]:8080", 403, "ACCESS_DENIED"},
		{"GET", "malformed", 403, "ACCESS_DENIED"},
		{"GET", "", 403, "ACCESS_DENIED"},
		{"GET", "bad-address:80", 403, "ACCESS_DENIED"},
		{"GET", "127.0.0.1:not-a-port", 403, "ACCESS_DENIED"},
		{"GET", "127.0.0.1:", 403, "ACCESS_DENIED"},
		{"POST", "192.0.2.1:8080", 403, "ACCESS_DENIED"},
		{"POST", "127.0.0.1:8080", 405, "INVALID_REQUEST"},
		{"HEAD", "[::1]:8080", 405, "INVALID_REQUEST"},
		{"OPTIONS", "127.0.0.1:8080", 405, "INVALID_REQUEST"},
	} {
		for _, serve := range []http.HandlerFunc{h.Live, h.Ready} {
			r := healthRequest(tc.method)
			r.RemoteAddr = tc.peer
			r.Header.Set("X-Forwarded-For", "127.0.0.1")
			r.Header.Set("Forwarded", "for=127.0.0.1")
			w := httptest.NewRecorder()
			w.Header().Set("X-Request-ID", "721b5492-98d1-4d85-bd96-8c7e813c9082")
			serve(w, r)
			var body struct {
				Error APIError `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || body.Error.Code != tc.code || body.Error.RequestID != w.Header().Get("X-Request-ID") || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("incorrect health rejection")
			}
			if tc.status == 405 && w.Header().Get("Allow") != "GET" {
				t.Fatal("405 did not advertise GET")
			}
		}
	}
}

func TestHealthAcceptsLoopbackAddressFamilies(t *testing.T) {
	h := newTestHealth(t, func(context.Context) error { return nil }, time.Second)
	for _, peer := range []string{"127.0.0.1:1234", "[::1]:1234", "[::ffff:127.0.0.1]:1234"} {
		for _, serve := range []http.HandlerFunc{h.Live, h.Ready} {
			r := healthRequest(http.MethodGet)
			r.RemoteAddr = peer
			r.Header.Set("Authorization", "Bearer irrelevant-invalid-token")
			r.Header.Set("X-Forwarded-For", "192.0.2.1")
			w := httptest.NewRecorder()
			serve(w, r)
			if w.Code != 200 {
				t.Fatal("loopback health required authentication or trusted forwarding data")
			}
		}
	}
}

func TestNewHealthRejectsMissingDependencyOrTimeout(t *testing.T) {
	probe := healthProbeFunc(func(context.Context) error { return nil })
	if _, err := NewHealth(nil, time.Second); err == nil {
		t.Fatal("nil probe accepted")
	}
	for _, timeout := range []time.Duration{0, -time.Second} {
		if _, err := NewHealth(probe, timeout); err == nil {
			t.Fatal("invalid timeout accepted")
		}
	}
}
