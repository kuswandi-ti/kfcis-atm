package handler

import (
	"net/http"
	"net/http/httptest"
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
