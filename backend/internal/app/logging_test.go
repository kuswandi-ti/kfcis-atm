package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

func decodeLogs(t *testing.T, output *bytes.Buffer) []map[string]any {
	t.Helper()
	var records []map[string]any
	decoder := json.NewDecoder(bytes.NewReader(output.Bytes()))
	for decoder.More() {
		var record map[string]any
		if err := decoder.Decode(&record); err != nil {
			t.Fatal(err)
		}
		records = append(records, record)
	}
	return records
}

func TestSharedLoggerJSONLevelAndEnvironment(t *testing.T) {
	var output bytes.Buffer
	var level slog.LevelVar
	logger := NewLogger(&output, &level, "development")
	logger.Debug("filtered")
	logger.Info("started")
	level.Set(slog.LevelError)
	logger.Warn("filtered")
	logger.Error("stopped")
	records := decodeLogs(t, &output)
	if len(records) != 2 {
		t.Fatalf("expected two log records, got %d", len(records))
	}
	for _, record := range records {
		if record["time"] == nil || record["service"] != "kfcis-atm" || record["environment"] != "development" || record["log_type"] != "operational" {
			t.Fatal("shared logger omitted its approved base metadata")
		}
	}
	if records[0]["level"] != "INFO" || records[1]["level"] != "ERROR" {
		t.Fatal("minimum level not applied")
	}
}

func TestServerDiagnosticsExcludeRawPayload(t *testing.T) {
	var output bytes.Buffer
	logger := NewLogger(&output, nil, "development")
	serverErrorLogger(logger).Printf("http: panic serving peer: password=secret token=secret SQL=secret")
	records := decodeLogs(t, &output)
	if len(records) != 1 || records[0]["error"] != "http_transport" || strings.Contains(output.String(), "secret") || records[0]["level"] != "ERROR" {
		t.Fatal("server fallback exposed raw diagnostic data")
	}
}

func TestCompositionLogsEarlyErrorsWithSafeRequestCorrelation(t *testing.T) {
	authenticationTestSettings(t)
	db, err := sql.Open("sqlserver", "sqlserver://synthetic:synthetic@127.0.0.1:1?database=synthetic")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	logger := NewLogger(&output, nil, "development")
	h, err := DevelopmentAuthenticationHandler(&App{environment: "development", databaseHandle: db, databaseConfig: config.DatabaseConfig{ConnectTimeout: time.Second}}, time.Second, logger)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/activations?password=private-data", strings.NewReader(`{"nik":"private-data","temporaryPassword":"private-data","unexpected":"private-data"}`))
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("X-Request-ID", "721b5492-98d1-4d85-bd96-8c7e813c9082")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 || strings.Contains(output.String(), "private-data") {
		t.Fatal("composition exposed request data or changed validation status")
	}
	records := decodeLogs(t, &output)
	if len(records) != 2 || records[0]["level"] != "WARN" || records[1]["path"] != "/api/v1/activations" {
		t.Fatal("composed pipeline did not log a safe validation failure")
	}
	for _, record := range records {
		if record["request_id"] != w.Header().Get("X-Request-ID") {
			t.Fatal("composition log correlation lost")
		}
	}
}

func TestLoggerInjectionRejectsAmbiguity(t *testing.T) {
	var output bytes.Buffer
	logger := NewLogger(&output, nil, "development")
	for _, supplied := range [][]*slog.Logger{{nil}, {logger, logger}} {
		if _, err := selectLogger("development", nil, supplied); err == nil {
			t.Fatal("invalid logger configuration accepted")
		}
	}
	if selected, err := selectLogger("development", nil, []*slog.Logger{logger}); err != nil || selected != logger {
		t.Fatal("provided logger not preserved")
	}
}

func TestHTTPServerFallbackUsesInjectedSafeLogger(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err = listener.Close(); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	logger := NewLogger(&output, nil, "development")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- ServeHTTPConfigured(ctx, address, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic("private-panic-password-token")
		}), time.Second, time.Second, time.Second, time.Second, logger)
	}()
	waitForTCPServer(t, address)
	response, requestErr := testHTTPClient().Get("http://" + address)
	if response != nil {
		_ = response.Body.Close()
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not shut down")
	}
	if requestErr == nil {
		t.Fatal("unrecovered server panic must interrupt the connection")
	}
	records := decodeLogs(t, &output)
	if len(records) == 0 || strings.Contains(output.String(), "private-panic-password-token") {
		t.Fatal("HTTP server fallback bypassed safe logging")
	}
	for _, record := range records {
		if record["error"] != "http_transport" || record["environment"] != "development" {
			t.Fatal("unexpected server diagnostic")
		}
	}
}

func TestAuthenticationAuditJSONHasSafePurposeAndUTCMetadata(t *testing.T) {
	var output bytes.Buffer
	sink := NewAuthenticationAuditSink(&output, nil, "development")
	event := domain.AuthenticationAuditEvent{ID: 41, OccurredAt: time.Date(2026, 12, 27, 8, 0, 0, 0, time.FixedZone("WIB", 7*60*60)), Type: "Login", Outcome: "Success", RequestID: "721b5492-98d1-4d85-bd96-8c7e813c9082"}
	sink(context.Background(), event)
	records := decodeLogs(t, &output)
	if len(records) != 1 || records[0]["log_type"] != "auth_audit" || records[0]["audit_event_id"] != float64(41) || records[0]["request_id"] != event.RequestID || records[0]["occurred_at"] != "2026-12-27T01:00:00Z" {
		t.Fatal("committed metadata lost its purpose, identity, UTC time, or correlation")
	}
	if strings.Count(output.String(), `"log_type"`) != 1 || !strings.HasSuffix(records[0]["time"].(string), "Z") {
		t.Fatal("duplicate purpose attribute or non-UTC audit log time")
	}
	for _, key := range []string{"nik", "email", "device_id", "session_id", "password", "otp", "token", "hash"} {
		if _, present := records[0][key]; present {
			t.Fatal("audit JSON exposed a private field")
		}
	}
}

func TestAuditJSONRespectsLevelAndRejectsUnsafeMetadata(t *testing.T) {
	var output bytes.Buffer
	var level slog.LevelVar
	level.Set(slog.LevelError)
	sink := NewAuthenticationAuditSink(&output, &level, "development")
	event := domain.AuthenticationAuditEvent{ID: 1, OccurredAt: time.Now().UTC(), Type: "OTPExpired", Outcome: "Failed", FailureCategory: "Expired"}
	sink(context.Background(), event)
	if output.Len() != 0 {
		t.Fatal("audit JSON ignored LOG_LEVEL")
	}
	level.Set(slog.LevelInfo)
	sink(context.Background(), event)
	records := decodeLogs(t, &output)
	if len(records) != 1 {
		t.Fatal("enabled JSON audit not emitted")
	}
	if _, ok := records[0]["request_id"]; ok {
		t.Fatal("background event fabricated a request ID")
	}
	output.Reset()
	event.Type = "private-credential"
	sink(context.Background(), event)
	records = decodeLogs(t, &output)
	if len(records) != 1 || records[0]["log_type"] != "operational" || records[0]["error"] != "audit_metadata_invalid" || strings.Contains(output.String(), "private-credential") {
		t.Fatal("unsafe audit metadata was serialized")
	}
}
