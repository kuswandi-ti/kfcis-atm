package app

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/handler"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/middleware"
)

type healthConnector struct{ ping func(context.Context) error }

func (c healthConnector) Connect(context.Context) (driver.Conn, error) {
	return healthConnection{ping: c.ping}, nil
}
func (c healthConnector) Driver() driver.Driver { return healthDriver{c: c} }

type healthDriver struct{ c healthConnector }

func (d healthDriver) Open(string) (driver.Conn, error) { return healthConnection{ping: d.c.ping}, nil }

type healthConnection struct{ ping func(context.Context) error }

func (c healthConnection) Ping(ctx context.Context) error { return c.ping(ctx) }
func (healthConnection) Close() error                     { return nil }
func (healthConnection) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("health must not prepare SQL")
}
func (healthConnection) Begin() (driver.Tx, error) {
	return nil, errors.New("health must not start a transaction")
}

func healthTestApp(t *testing.T, connectTimeout time.Duration, ping func(context.Context) error) *App {
	t.Helper()
	db := sql.OpenDB(healthConnector{ping: ping})
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return &App{environment: "development", databaseHandle: db, databaseConfig: config.DatabaseConfig{ConnectTimeout: connectTimeout}}
}

func TestDevelopmentHealthBypassesAuthenticationLimitsAndWritesNoSQL(t *testing.T) {
	authenticationTestSettings(t)
	var output bytes.Buffer
	calls := 0
	a := healthTestApp(t, time.Second, func(context.Context) error { calls++; return errors.New("private-sql-credential") })
	h, err := DevelopmentAuthenticationHandler(a, time.Second, NewLogger(&output, nil, "development"))
	if err != nil {
		t.Fatal(err)
	}
	request := func(path string, want int) {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, path+"?token=private-sql-credential", nil)
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("X-Request-ID", "721b5492-98d1-4d85-bd96-8c7e813c9082")
		r.Header.Set("Authorization", "Bearer private-sql-credential")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Request-ID") != r.Header.Get("X-Request-ID") || strings.Contains(w.Body.String(), "private-sql-credential") {
			t.Fatalf("health status = %d, want %d", w.Code, want)
		}
		if want == 503 && !strings.Contains(w.Body.String(), r.Header.Get("X-Request-ID")) {
			t.Fatal("health error lost its correlation")
		}
	}
	// More requests than the Development bucket capacity prove health does not
	// invoke authentication limiters or their SQL audit path.
	for i := 0; i < 25; i++ {
		request("/api/v1/health/live", 200)
	}
	if calls != 0 {
		t.Fatal("liveness contacted SQL")
	}
	request("/api/v1/health/ready", 503)
	if calls != 1 {
		t.Fatal("readiness did not use exactly one PingContext")
	}
	if strings.Contains(output.String(), "private-sql-credential") {
		t.Fatal("health leaked request or SQL details")
	}
	records := decodeLogs(t, &output)
	if len(records) != 27 {
		t.Fatal("expected 26 access records and one technical failure")
	}
	for _, record := range records {
		if record["request_id"] != "721b5492-98d1-4d85-bd96-8c7e813c9082" {
			t.Fatal("health log lost correlation")
		}
		if path, ok := record["path"]; ok && path != "/api/v1/health/live" && path != "/api/v1/health/ready" {
			t.Fatal("health access path was not the server pattern")
		}
	}
	// Health traffic must not consume the application limiter's burst.
	r := httptest.NewRequest(http.MethodPost, "/api/v1/activations", strings.NewReader(`{}`))
	r.RemoteAddr = "127.0.0.1:1234"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 422 {
		t.Fatal("health consumed the authentication quota")
	}
}

func TestDevelopmentHealthSelectsMinimumExistingTimeout(t *testing.T) {
	for _, tc := range []struct{ connect, request, want time.Duration }{
		{time.Second, 3 * time.Second, time.Second},
		{3 * time.Second, time.Second, time.Second},
	} {
		start := time.Now()
		a := healthTestApp(t, tc.connect, func(ctx context.Context) error {
			deadline, ok := ctx.Deadline()
			if !ok || deadline.Before(start.Add(tc.want)) || deadline.After(time.Now().Add(tc.want)) {
				t.Fatal("probe did not receive the minimum configured timeout")
			}
			return nil
		})
		h, err := withDevelopmentHealth(a, tc.request, http.NotFoundHandler())
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodGet, "/api/v1/health/ready", nil)
		r.RemoteAddr = "127.0.0.1:1234"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal("successful current ping did not override false startup snapshot")
		}
	}
}

func TestDevelopmentHealthCompositionRejectsInvalidSetup(t *testing.T) {
	valid := healthTestApp(t, time.Second, func(context.Context) error { return nil })
	for _, a := range []*App{nil, {}, {environment: "production", databaseHandle: valid.Database(), databaseConfig: valid.DatabaseConfig()}, {environment: "development", databaseHandle: valid.Database()}} {
		if _, err := withDevelopmentHealth(a, time.Second, http.NotFoundHandler()); err == nil {
			t.Fatal("invalid health composition accepted")
		}
	}
	if _, err := withDevelopmentHealth(valid, 0, http.NotFoundHandler()); err == nil {
		t.Fatal("zero request timeout accepted")
	}
	if _, err := withDevelopmentHealth(valid, time.Second, nil); err == nil {
		t.Fatal("nil application accepted")
	}
}

func TestComposedHealthMethodPeerAndRecoveryPolicies(t *testing.T) {
	authenticationTestSettings(t)
	var output bytes.Buffer
	probeCalls := 0
	a := healthTestApp(t, time.Second, func(context.Context) error { probeCalls++; panic("private-panic-credential") })
	h, err := DevelopmentAuthenticationHandler(a, time.Second, NewLogger(&output, nil, "development"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, path, peer string
		want               int
	}{
		{"POST", "/api/v1/health/live", "127.0.0.1:1234", 405},
		{"HEAD", "/api/v1/health/ready", "[::1]:1234", 405},
		{"GET", "/api/v1/health/ready", "192.0.2.1:1234", 403},
		{"GET", "/api/v1/health/ready", "127.0.0.1:1234", 500},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.RemoteAddr = tc.peer
		r.Header.Set("X-Forwarded-For", "127.0.0.1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want || w.Header().Get("X-Request-ID") == "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("health policy or outer middleware missing")
		}
		if tc.want == 405 && w.Header().Get("Allow") != "GET" {
			t.Fatal("health method policy bypassed")
		}
	}
	if probeCalls != 1 || strings.Contains(output.String(), "private-panic-credential") {
		t.Fatal("rejected requests probed SQL or recovery logged secrets")
	}
}

func TestDevelopmentHealthOverHTTP(t *testing.T) {
	authenticationTestSettings(t)
	var calls atomic.Int32
	a := healthTestApp(t, time.Second, func(context.Context) error {
		if calls.Add(1) == 1 {
			return errors.New("private-connectivity-diagnostic")
		}
		return nil
	})
	var output bytes.Buffer
	h, err := DevelopmentAuthenticationHandler(a, time.Second, NewLogger(&output, nil, "development"))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	for _, tc := range []struct {
		method, path string
		status       int
		payload      string
	}{
		{"GET", "/api/v1/health/live", 200, `"status":"alive"`},
		{"GET", "/api/v1/health/ready", 503, `"code":"SERVICE_UNAVAILABLE"`},
		{"GET", "/api/v1/health/ready", 200, `"status":"ready"`},
		{"HEAD", "/api/v1/health/ready", 405, ""},
	} {
		req, err := http.NewRequest(tc.method, server.URL+tc.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Request-ID", "721b5492-98d1-4d85-bd96-8c7e813c9082")
		response, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, readErr := io.ReadAll(response.Body)
		closeErr := response.Body.Close()
		if readErr != nil || closeErr != nil {
			t.Fatal("could not read health HTTP response")
		}
		if response.StatusCode != tc.status || response.Header.Get("Cache-Control") != "no-store" || response.Header.Get("X-Request-ID") != req.Header.Get("X-Request-ID") {
			t.Fatal("HTTP health contract differs from handler contract")
		}
		if tc.method == "HEAD" {
			if len(body) != 0 || response.Header.Get("Allow") != "GET" {
				t.Fatal("HEAD method rejection violated HTTP semantics")
			}
		} else if !strings.Contains(string(body), tc.payload) || strings.Contains(string(body), "private-connectivity-diagnostic") {
			t.Fatal("health HTTP payload is incorrect or unsafe")
		}
	}
	if calls.Load() != 2 {
		t.Fatal("live/HEAD probed database or ready reused a cached result")
	}
}

func TestHealthRoutingPreservesPreRouterApplicationLogPattern(t *testing.T) {
	var output bytes.Buffer
	logger := NewLogger(&output, nil, "development")
	a := healthTestApp(t, time.Second, func(context.Context) error { t.Fatal("application rejection probed SQL"); return nil })
	limited := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = handler.WriteError(w, http.StatusTooManyRequests, handler.APIError{Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak permintaan. Silakan coba kembali nanti."})
	})
	router, err := withDevelopmentHealth(a, time.Second, limited)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.RequestID(middleware.AccessLogging(middleware.Recovery(router, logger), logger)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/private-unmatched-path", nil))
	records := decodeLogs(t, &output)
	if len(records) != 2 || records[1]["path"] != "" || w.Code != 429 || w.Header().Get("Cache-Control") != "" {
		t.Fatal("health routing changed application rejection metadata or headers")
	}
}
