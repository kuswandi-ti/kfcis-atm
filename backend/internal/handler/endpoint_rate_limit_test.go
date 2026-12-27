package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

func TestDevelopmentActivationLimitIgnoresForwardingHeaders(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/activations", nil)
	r.RemoteAddr = "127.0.0.1:3000"
	r.Header.Set("X-Forwarded-For", "203.0.113.7")
	limits, err := DevelopmentStartActivationLimit(r)
	if err != nil || len(limits) != 1 || limits[0].Key != "start-activation:127.0.0.1" || limits[0].MaxRequests != 5 {
		t.Fatal("development peer limit incorrect")
	}
	r.RemoteAddr = "203.0.113.7:3000"
	if _, err = DevelopmentStartActivationLimit(r); err == nil {
		t.Fatal("non-loopback peer accepted")
	}
}

func TestPasswordResetRateLimitsUsePseudonymousKeysAndRestoreBody(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/password-resets", strings.NewReader(`{"email":"Member@example.invalid"}`))
	request.RemoteAddr = "127.0.0.1:4321"
	limits, err := PasswordResetRequestLimit(request)
	if err != nil || len(limits) != 2 {
		t.Fatalf("PasswordResetRequestLimit() limits=%d err=%v", len(limits), err)
	}
	if limits[0].Key != "password-reset-ip:127.0.0.1" || limits[0].MaxRequests != 5 || limits[0].Window.String() != "15m0s" {
		t.Fatalf("unexpected reset IP limit: %#v", limits[0])
	}
	if strings.Contains(limits[1].Key, "Member@example.invalid") || !strings.HasPrefix(limits[1].Key, "password-reset-email:") {
		t.Fatalf("email identity was not pseudonymized: %q", limits[1].Key)
	}
	var body struct {
		Email string `json:"email"`
	}
	if err = json.NewDecoder(request.Body).Decode(&body); err != nil || body.Email != "Member@example.invalid" {
		t.Fatal("rate limit selector did not restore request body")
	}
}

func TestEndpointRateLimitRejectsAndAudits(t *testing.T) {
	limiter, _ := service.NewLocalSlidingWindow(10)
	audit := &auditStub{}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h, err := EndpointRateLimit(next, limiter, audit, DevelopmentStartActivationLimit)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.RemoteAddr = "127.0.0.1:1234"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := http.StatusNoContent
		if i == 5 {
			want = http.StatusTooManyRequests
		}
		if w.Code != want {
			t.Fatalf("request %d: status %d, want %d", i, w.Code, want)
		}
	}
	if audit.calls != 1 {
		t.Fatal("rate rejection was not audited")
	}
}
