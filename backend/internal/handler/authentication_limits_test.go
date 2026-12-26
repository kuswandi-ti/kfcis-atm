package handler

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

type peerLimitStub struct {
	allowed bool
	err     error
	peer    string
}

func (s *peerLimitStub) Allow(peer string) (bool, error) { s.peer = peer; return s.allowed, s.err }

func TestDevelopmentPeerLimitsFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, peer               string
		allowed, fail, auditFail bool
		want                     int
	}{
		{"allow IPv4", "127.0.0.1:1234", true, false, false, 204},
		{"allow IPv6", "[::1]:1234", true, false, false, 204},
		{"remote denied", "203.0.113.1:1234", true, false, false, 503},
		{"missing port", "127.0.0.1", true, false, false, 503},
		{"invalid IP", "invalid:1234", true, false, false, 503},
		{"limiter failure", "127.0.0.1:1234", false, true, false, 503},
		{"rejection", "127.0.0.1:1234", false, false, false, 429},
		{"audit failure", "127.0.0.1:1234", false, false, true, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			limiter := &peerLimitStub{allowed: tc.allowed}
			audit := &auditStub{}
			if tc.fail {
				limiter.err = errors.New("synthetic internal failure")
			}
			if tc.auditFail {
				audit.err = errors.New("synthetic audit failure")
			}
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called = true; w.WriteHeader(204) })
			h, err := DevelopmentPeerRateLimit(next, limiter, audit)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tc.peer
			r.Header.Set("X-Forwarded-For", "127.0.0.1")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want || called != (tc.want == 204) || strings.Contains(w.Body.String(), "synthetic") {
				t.Fatalf("status=%d called=%v", w.Code, called)
			}
			if (tc.want == 429 || tc.auditFail) && audit.calls != 1 {
				t.Fatal("rejection not audited")
			}
		})
	}
	if _, err := DevelopmentPeerRateLimit(nil, &peerLimitStub{}, &auditStub{}); err == nil {
		t.Fatal("nil next accepted")
	}
}

type resolverStub struct {
	id      string
	err     error
	calls   int
	digest  [32]byte
	refresh bool
}

func (s *resolverStub) RateLimitSessionID(_ context.Context, digest [sha256.Size]byte, refresh bool) (string, error) {
	s.calls++
	s.digest = digest
	s.refresh = refresh
	return s.id, s.err
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errors.New("synthetic read failure") }
func (brokenBody) Close() error             { return nil }

func TestSessionLimitValidatesAndPreservesBody(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		t.Run(map[bool]string{true: "refresh", false: "access"}[refresh], func(t *testing.T) {
			resolver := &resolverStub{id: "synthetic-session"}
			selector, err := SessionLimit(resolver, refresh)
			if err != nil {
				t.Fatal(err)
			}
			body := `{"refreshToken":"synthetic-token"}`
			r := httptest.NewRequest("POST", "/", strings.NewReader(body))
			r.Header.Set("Authorization", "Bearer synthetic-token")
			limits, err := selector(r)
			if err != nil || len(limits) != 1 || !strings.HasSuffix(limits[0].Key, "synthetic-session") || limits[0].MaxRequests != 30 {
				t.Fatalf("limits=%v err=%v", limits, err)
			}
			if resolver.calls != 1 || resolver.digest != security.HashOpaqueToken("synthetic-token") || resolver.refresh != refresh {
				t.Fatal("resolver did not receive token digest and token type")
			}
			if refresh {
				data, err := io.ReadAll(r.Body)
				if err != nil || string(data) != body {
					t.Fatal("selector consumed or changed body")
				}
			}
			resolver.err = errors.New("synthetic resolver failure")
			r.Body = io.NopCloser(strings.NewReader(body))
			if _, err = selector(r); err == nil {
				t.Fatal("resolver failure hidden")
			}
		})
	}
	selector, err := SessionLimit(&resolverStub{}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []io.ReadCloser{nil, brokenBody{}, io.NopCloser(strings.NewReader(strings.Repeat("x", 65537)))} {
		r := httptest.NewRequest("POST", "/", nil)
		r.Body = body
		if _, err = selector(r); err == nil {
			t.Fatal("unreadable or oversized body accepted")
		}
	}
	for _, body := range []string{`{}`, `{`, `{"refreshToken":""}`} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		limits, err := selector(r)
		if err != nil || len(limits) != 1 || limits[0].Key != "refresh:unknown" {
			t.Fatal("invalid token did not share unknown limit")
		}
	}
	if _, err = SessionLimit(nil, false); err == nil {
		t.Fatal("nil resolver accepted")
	}
}

type endpointLimitStub struct {
	allowed bool
	err     error
}

func (s endpointLimitStub) AllowNow([]service.SlidingWindowLimit) (bool, error) {
	return s.allowed, s.err
}

func TestEndpointLimitFailures(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		selectErr, limitErr, auditErr error
		want                          int
	}{
		{"invalid body", ErrInvalidJSONRequest, nil, nil, 400},
		{"selector unavailable", errors.New("synthetic"), nil, nil, 503},
		{"limiter unavailable", nil, errors.New("synthetic"), nil, 503},
		{"audit unavailable", nil, nil, errors.New("synthetic"), 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("failure reached endpoint") })
			h, err := EndpointRateLimit(next, endpointLimitStub{err: tc.limitErr}, &auditStub{err: tc.auditErr}, func(*http.Request) ([]service.SlidingWindowLimit, error) { return nil, tc.selectErr })
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/", nil))
			if w.Code != tc.want || strings.Contains(w.Body.String(), "synthetic") {
				t.Fatalf("HTTP %d", w.Code)
			}
		})
	}
	if _, err := EndpointRateLimit(nil, nil, nil, nil); err == nil {
		t.Fatal("missing dependencies accepted")
	}
}

func TestActivationEmailLimitCanonicalizesIdentifier(t *testing.T) {
	id := "721b5492-98d1-4d85-bd96-8c7e813c9082"
	var key string
	for _, value := range []string{id, strings.ToUpper(id)} {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("activationId", value)
		limits, err := ActivationEmailLimit(r)
		if err != nil || len(limits) != 1 || limits[0].MaxRequests != 5 {
			t.Fatal("activation limit invalid")
		}
		if key != "" && limits[0].Key != key {
			t.Fatal("case changes bypass quota")
		}
		key = limits[0].Key
	}
	if _, err := ActivationEmailLimit(nil); err == nil {
		t.Fatal("nil request accepted")
	}
	for _, value := range []string{"invalid", ""} {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("activationId", value)
		limits, err := ActivationEmailLimit(r)
		if err != nil || len(limits) != 1 || limits[0].Key == key {
			t.Fatal("invalid activation limit")
		}
	}
}
