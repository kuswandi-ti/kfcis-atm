package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type globalLimitStub struct {
	allowed bool
	err     error
}

func (s globalLimitStub) Allow() (bool, error) { return s.allowed, s.err }

type auditStub struct {
	calls int
	err   error
}

func (s *auditStub) RecordRateLimitRejection(context.Context) error { s.calls++; return s.err }

func TestGlobalRateLimitResponses(t *testing.T) {
	for _, tc := range []struct {
		name               string
		allowed            bool
		limitErr, auditErr error
		status             int
		auditCalls         int
		code               string
	}{
		{"allowed", true, nil, nil, 204, 0, ""},
		{"rejected", false, nil, nil, 429, 1, "RATE_LIMIT_EXCEEDED"},
		{"limiter failure", false, errors.New("internal"), nil, 503, 0, "SERVICE_UNAVAILABLE"},
		{"audit failure", false, nil, errors.New("internal"), 503, 1, "SERVICE_UNAVAILABLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			audit := &auditStub{err: tc.auditErr}
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
			h, err := GlobalRateLimit(next, globalLimitStub{allowed: tc.allowed, err: tc.limitErr}, audit)
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			if w.Code != tc.status || audit.calls != tc.auditCalls || (tc.code != "" && !strings.Contains(w.Body.String(), tc.code)) || strings.Contains(w.Body.String(), "internal") {
				t.Fatalf("status=%d audit=%d body=%s", w.Code, audit.calls, w.Body.String())
			}
		})
	}
}
