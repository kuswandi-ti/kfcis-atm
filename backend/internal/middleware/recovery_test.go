package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/handler"
)

type panicFormatter struct{}

func (panicFormatter) Error() string { panic("panic formatter must never be called") }

func TestRecoveryReturnsSafeCorrelatedErrorAndLogsOnce(t *testing.T) {
	for _, payload := range []any{"secret-password-otp-token", errors.New("secret-password-otp-token"), map[string]string{"password": "secret-password-otp-token"}, panicFormatter{}} {
		logger, output := captureLogger()
		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "9999")
			w.Header().Set("Content-Encoding", "gzip")
			panic(payload)
		})
		r := httptest.NewRequest(http.MethodGet, "/secret-password-otp-token", nil)
		r.Header.Set("X-Request-ID", testCorrelation)
		w := httptest.NewRecorder()
		handler.RequestID(AccessLogging(Recovery(next, logger), logger)).ServeHTTP(w, r)
		if w.Code != 500 || !strings.Contains(w.Body.String(), `"code":"INTERNAL_ERROR"`) || !strings.Contains(w.Body.String(), testCorrelation) {
			t.Fatal("panic did not produce the approved correlated error")
		}
		if w.Header().Get("Content-Length") != "" || w.Header().Get("Content-Encoding") != "" {
			t.Fatal("recovered error retained stale response representation headers")
		}
		if strings.Contains(output.String()+w.Body.String(), "secret-password-otp-token") || strings.Contains(w.Body.String(), "stack") {
			t.Fatal("panic payload or internal stack escaped")
		}
		records := logRecords(t, output)
		if len(records) != 2 || records[0]["error"] != "panic" || records[0]["stack"] == nil || records[1]["status"] != float64(500) {
			t.Fatal("panic must be recorded once alongside its access record")
		}
	}
}

func catchAbort(fn func()) (value any) {
	defer func() { value = recover() }()
	fn()
	return nil
}

func TestRecoveryAbortsCommittedResponseWithoutAppendingError(t *testing.T) {
	logger, output := captureLogger()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("partial"))
		panic("secret")
	})
	w := httptest.NewRecorder()
	value := catchAbort(func() {
		AccessLogging(Recovery(next, logger), logger).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	})
	if value != http.ErrAbortHandler || w.Body.String() != "partial" || w.Code != 200 {
		t.Fatal("committed response was not aborted safely")
	}
	records := logRecords(t, output)
	if len(records) != 2 || records[1]["completed"] != false || records[1]["status"] != float64(200) {
		t.Fatal("partial response incorrectly logged as complete")
	}
}

func TestRecoveryPreservesExplicitHTTPAbort(t *testing.T) {
	logger, output := captureLogger()
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	value := catchAbort(func() {
		AccessLogging(Recovery(next, logger), logger).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	})
	records := logRecords(t, output)
	if value != http.ErrAbortHandler || len(records) != 1 || records[0]["status"] != float64(0) || records[0]["completed"] != false {
		t.Fatal("explicit abort became an implicit successful response")
	}
}

func TestRecoveryHandlesInvalidStatusBeforeHeadersWereCommitted(t *testing.T) {
	logger, output := captureLogger()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(0) })
	w := httptest.NewRecorder()
	AccessLogging(Recovery(next, logger), logger).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "INTERNAL_ERROR") {
		t.Fatal("invalid status was incorrectly treated as a committed response")
	}
	if records := logRecords(t, output); len(records) != 2 || records[1]["status"] != float64(500) {
		t.Fatal("invalid status was not recorded as a recovered failure")
	}
}
