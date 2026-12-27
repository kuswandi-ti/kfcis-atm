package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type sessionValidatorFunc func(context.Context, string, time.Time) (domain.CurrentSession, error)

func (f sessionValidatorFunc) Validate(ctx context.Context, token string, now time.Time) (domain.CurrentSession, error) {
	return f(ctx, token, now)
}

func TestBearerAuthenticationRequiresSingleValidSession(t *testing.T) {
	want := domain.CurrentSession{NIK: "synthetic-member", SessionID: "synthetic-session"}
	called := false
	validator := sessionValidatorFunc(func(_ context.Context, token string, _ time.Time) (domain.CurrentSession, error) {
		if token != "valid-token" {
			t.Fatalf("validator token = %q", token)
		}
		return want, nil
	})
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		got, ok := AuthenticatedSession(r.Context())
		if !ok || got != want {
			t.Fatalf("authenticated session = %#v, %v", got, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	h, err := BearerAuthentication(next, validator)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer valid-token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent || !called {
		t.Fatalf("status/called = %d/%v", w.Code, called)
	}
}

func TestBearerAuthenticationRejectsMissingMalformedDuplicateAndInvalidTokens(t *testing.T) {
	validator := sessionValidatorFunc(func(context.Context, string, time.Time) (domain.CurrentSession, error) {
		return domain.CurrentSession{}, domain.ErrSessionInvalid
	})
	h, err := BearerAuthentication(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("protected handler was called")
	}), validator)
	if err != nil {
		t.Fatal(err)
	}
	for _, headers := range [][]string{nil, {"Activation token"}, {"Bearer"}, {"Bearer a b"}, {"Bearer first", "Bearer second"}, {"Bearer invalid"}} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		for _, value := range headers {
			r.Header.Add("Authorization", value)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("headers %v: status = %d", headers, w.Code)
		}
	}
}

func TestBearerAuthenticationFailsClosedOnValidatorError(t *testing.T) {
	h, err := BearerAuthentication(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("protected handler was called")
	}), sessionValidatorFunc(func(context.Context, string, time.Time) (domain.CurrentSession, error) {
		return domain.CurrentSession{}, errors.New("database detail")
	}))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), "database detail") {
		t.Fatalf("unsafe validator failure response: %d %s", w.Code, w.Body.String())
	}
}

func TestBearerAuthenticationRejectsInactiveMember(t *testing.T) {
	h, err := BearerAuthentication(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("inactive member reached protected handler")
	}), sessionValidatorFunc(func(context.Context, string, time.Time) (domain.CurrentSession, error) {
		return domain.CurrentSession{}, domain.ErrMemberInactive
	}))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer synthetic-token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "MEMBER_INACTIVE") {
		t.Fatalf("inactive response = %d %s", w.Code, w.Body.String())
	}
}

func TestDevelopmentBearerPolicyThroughRouter(t *testing.T) {
	protected := map[Operation]bool{
		OperationLogoutCurrentSession: true, OperationValidateCurrentSession: true,
		OperationGetActiveDevices: true, OperationLogoutDevice: true,
		OperationLogoutOtherDevices: true, OperationGetDeviceSessionStatus: true,
		OperationChangePassword: true,
	}
	identity := domain.CurrentSession{NIK: "synthetic-owner", SessionID: "synthetic-session"}
	validator := sessionValidatorFunc(func(_ context.Context, token string, _ time.Time) (domain.CurrentSession, error) {
		if token != "synthetic-valid" {
			return domain.CurrentSession{}, domain.ErrSessionInvalid
		}
		return identity, nil
	})
	operations := make(map[Operation]http.Handler)
	for _, operation := range authenticationOperations {
		operations[operation] = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got, ok := AuthenticatedSession(r.Context())
			if protected[operation] && (!ok || got != identity) {
				t.Errorf("%s did not receive validated identity", operation)
			}
			if !protected[operation] && ok {
				t.Errorf("%s unexpectedly received Bearer identity", operation)
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
	if err := protectDevelopmentBearerOperations(operations, validator); err != nil {
		t.Fatal(err)
	}
	router, err := NewAuthenticationRouter(operations)
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range routesForOperations(authenticationOperations) {
		method, path, _ := strings.Cut(route.pattern, " ")
		path = strings.ReplaceAll(path, "{activationId}", "623e4567-e89b-42d3-a456-426614174000")
		path = strings.ReplaceAll(path, "{deviceId}", "623e4567-e89b-42d3-a456-426614174000")
		path = strings.ReplaceAll(path, "{resetRequestId}", "synthetic-reset")
		for _, token := range []string{"", "synthetic-invalid", "synthetic-valid"} {
			r := httptest.NewRequest(method, path, nil)
			if token != "" {
				r.Header.Set("Authorization", "Bearer "+token)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			want := http.StatusNoContent
			if protected[route.operation] && token != "synthetic-valid" {
				want = http.StatusUnauthorized
			}
			if w.Code != want {
				t.Errorf("%s credential=%q status=%d want=%d", route.operation, token, w.Code, want)
			}
		}
	}
}
