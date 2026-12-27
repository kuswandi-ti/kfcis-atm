package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	mssql "github.com/microsoft/go-mssqldb"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/handler"
)

const testCorrelation = "721b5492-98d1-4d85-bd96-8c7e813c9082"

func captureLogger() (*slog.Logger, *bytes.Buffer) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil)).With("service", "kfcis-atm", "environment", "development", "log_type", "operational")
	return logger, &output
}

func logRecords(t *testing.T, output *bytes.Buffer) []map[string]any {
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

func TestAccessLoggingCorrelatesSafeDatabaseFailureAndRoute(t *testing.T) {
	logger, output := captureLogger()
	secret := "sensitive-password-OTP-token-email-nik"
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/activations/{activationId}", func(w http.ResponseWriter, _ *http.Request) {
		cause := fmt.Errorf("query failed: %w", mssql.Error{Message: "SELECT credential " + secret})
		status, value := handler.MapAuthenticationError(cause)
		_ = handler.WriteFailure(w, cause, status, value)
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/activations/"+secret+"?email="+secret, strings.NewReader(secret))
	r.Header.Set("X-Request-ID", testCorrelation)
	r.Header.Set("Authorization", "Bearer "+secret)
	r.Header.Set("Cookie", secret)
	r.Header.Set("X-Forwarded-For", secret)
	w := httptest.NewRecorder()
	handler.RequestID(AccessLogging(Recovery(mux, logger), logger)).ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String()+output.String(), secret) {
		t.Fatal("database failure was misreported or sensitive data escaped")
	}
	var response struct{ Error handler.APIError }
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Error.RequestID != testCorrelation {
		t.Fatal("error correlation does not match request")
	}
	records := logRecords(t, output)
	if len(records) != 2 || records[0]["level"] != "ERROR" || records[0]["error"] != "database" || records[0]["code"] != "SERVICE_UNAVAILABLE" {
		t.Fatalf("expected one classified failure and one access record: %#v", records)
	}
	for _, record := range records {
		if record["request_id"] != testCorrelation || record["log_type"] != "operational" {
			t.Fatal("request correlation or log purpose lost")
		}
	}
	if records[1]["path"] != "/api/v1/activations/{activationId}" || records[1]["status"] != float64(503) || records[1]["duration"] == "" {
		t.Fatal("access metadata did not use the server route and actual status")
	}
}

func TestAccessLoggingExpectedFailuresAndSuccess(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNoContent, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			logger, output := captureLogger()
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if status >= 400 && status < 500 {
					_ = handler.WriteError(w, status, handler.APIError{Code: "ACCESS_DENIED", Message: "Akses ditolak."})
					return
				}
				w.WriteHeader(status)
				w.WriteHeader(http.StatusTeapot)
			})
			AccessLogging(next, logger).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/secret?token=secret", nil))
			records := logRecords(t, output)
			want := 1
			if status >= 400 {
				want = 2
				level := "WARN"
				if status >= 500 {
					level = "ERROR"
				}
				if records[0]["level"] != level {
					t.Fatal("expected business and technical failures to have distinct severity")
				}
			}
			if len(records) != want || records[len(records)-1]["status"] != float64(status) || records[len(records)-1]["path"] != "" {
				t.Fatal("status overwritten or unrecognized URL logged")
			}
		})
	}
}

type sensitiveWriter struct{ http.ResponseWriter }

func (sensitiveWriter) Write([]byte) (int, error) {
	return 0, errors.New("secret-transport-diagnostic")
}

func TestAccessLoggingObservesResponseFailureWithoutErrorText(t *testing.T) {
	logger, output := captureLogger()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("body")) })
	AccessLogging(next, logger).ServeHTTP(sensitiveWriter{httptest.NewRecorder()}, httptest.NewRequest(http.MethodGet, "/", nil))
	records := logRecords(t, output)
	if len(records) != 2 || records[0]["error"] != "response_write" || records[1]["completed"] != false || strings.Contains(output.String(), "secret-transport-diagnostic") {
		t.Fatal("response write failure hidden or raw diagnostic logged")
	}
}

type sensitiveFlusher struct{ http.ResponseWriter }

func (sensitiveFlusher) FlushError() error { return errors.New("secret-flush-diagnostic") }

func TestAccessLoggingFlushFailureIsIncomplete(t *testing.T) {
	logger, output := captureLogger()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := http.NewResponseController(w).Flush(); err == nil {
			t.Fatal("expected a transport failure")
		}
	})
	AccessLogging(next, logger).ServeHTTP(sensitiveFlusher{httptest.NewRecorder()}, httptest.NewRequest(http.MethodGet, "/", nil))
	records := logRecords(t, output)
	if len(records) != 2 || records[0]["error"] != "response_write" || records[1]["completed"] != false || strings.Contains(output.String(), "secret-flush-diagnostic") {
		t.Fatal("flush failure was logged as a complete response or exposed its diagnostic")
	}
}

func TestAccessLoggingEarlyRejectionAndUnknownMethod(t *testing.T) {
	logger, output := captureLogger()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		status, value := handler.NewServiceUnavailableError("")
		_ = handler.WriteFailure(w, context.DeadlineExceeded, status, value)
	})
	handler.RequestID(AccessLogging(next, logger)).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("private-secret", "/?token=secret", nil))
	records := logRecords(t, output)
	if records[0]["error"] != "timeout" || records[1]["path"] != "" || records[1]["method"] != "OTHER" || records[1]["request_id"] == "" || strings.Contains(output.String(), "secret") {
		t.Fatal("pre-router failure lacked safe classification/correlation")
	}
}

func TestAccessWriterPreservesResponseControllerFlushAndUnwrap(t *testing.T) {
	underlying := httptest.NewRecorder()
	response := &responseWriter{ResponseWriter: underlying}
	if err := http.NewResponseController(response).Flush(); err != nil || !underlying.Flushed || response.status != 200 {
		t.Fatal("response controller flush failed")
	}
	if response.Unwrap() != underlying {
		t.Fatal("response writer did not expose its underlying transport")
	}
	if _, _, err := response.Hijack(); !errors.Is(err, http.ErrNotSupported) {
		t.Fatal("unsupported hijacking did not preserve transport error")
	}
}

func TestConcurrentRequestsKeepTheirOwnCorrelation(t *testing.T) {
	logger, output := captureLogger()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = handler.WriteError(w, http.StatusUnauthorized, handler.APIError{Code: "SESSION_INVALID", Message: "Sesi tidak valid."})
	})
	h := handler.RequestID(AccessLogging(Recovery(next, logger), logger))
	var workers sync.WaitGroup
	for i := 0; i < 20; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			id := fmt.Sprintf("721b5492-98d1-4d85-bd96-%012d", i)
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("X-Request-ID", id)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 401 || w.Header().Get("X-Request-ID") != id || !strings.Contains(w.Body.String(), id) {
				t.Error("request received another request's correlation or status")
			}
		}(i)
	}
	workers.Wait()
	counts := make(map[string]int)
	for _, record := range logRecords(t, output) {
		counts[record["request_id"].(string)]++
	}
	if len(counts) != 20 {
		t.Fatal("request correlations were mixed")
	}
	for _, count := range counts {
		if count != 2 {
			t.Fatal("expected one failure and one access record per request")
		}
	}
}

type rejectingLimiter struct{ err error }

func (l rejectingLimiter) Allow() (bool, error) { return false, l.err }

type rejectionAudit struct {
	calls int
	err   error
}

func (a *rejectionAudit) RecordRateLimitRejection(context.Context) error { a.calls++; return a.err }

func TestGlobalRateRejectionIsLoggedOutsideRouterWithoutSensitiveMetadata(t *testing.T) {
	for _, auditFailure := range []bool{false, true} {
		logger, output := captureLogger()
		audit := &rejectionAudit{}
		want := 429
		if auditFailure {
			audit.err = errors.New("secret-audit-diagnostic")
			want = 503
		}
		limited, err := handler.GlobalRateLimit(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("rejected request reached the router")
		}), rejectingLimiter{}, audit)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodPost, "/secret-audit-diagnostic", strings.NewReader("secret-audit-diagnostic"))
		w := httptest.NewRecorder()
		handler.RequestID(AccessLogging(Recovery(limited, logger), logger)).ServeHTTP(w, r)
		records := logRecords(t, output)
		if audit.calls != 1 || w.Code != want || len(records) != 2 || records[1]["path"] != "" || strings.Contains(output.String()+w.Body.String(), "secret-audit-diagnostic") {
			t.Fatal("global rejection was not audited/logged safely before routing")
		}
	}
}
