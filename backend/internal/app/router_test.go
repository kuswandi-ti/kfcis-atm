package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewRouterRegistersEveryV1Route(t *testing.T) {
	handlers := make(map[Operation]http.Handler, len(apiRoutes))
	for _, item := range apiRoutes {
		operation := item.operation
		handlers[operation] = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-Test-Operation", string(operation))
			w.WriteHeader(http.StatusNoContent)
		})
	}

	router, err := NewRouter(handlers)
	if err != nil {
		t.Fatalf("NewRouter() error = %v", err)
	}

	for _, item := range apiRoutes {
		t.Run(string(item.operation), func(t *testing.T) {
			path := strings.NewReplacer(
				"{activationId}", "activation-test",
				"{resetRequestId}", "reset-test",
				"{deviceId}", "device-test",
				"{loanId}", "123",
			).Replace(pathFromPattern(item.pattern))
			request := httptest.NewRequest(methodFromPattern(item.pattern), path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
			}
			if got := response.Header().Get("X-Test-Operation"); got != string(item.operation) {
				t.Fatalf("handler operation = %q, want %q", got, item.operation)
			}
		})
	}
}

func TestNewRouterRequiresAllHandlers(t *testing.T) {
	handlers := make(map[Operation]http.Handler, len(apiRoutes)-1)
	for _, item := range apiRoutes[1:] {
		handlers[item.operation] = http.NotFoundHandler()
	}

	if _, err := NewRouter(handlers); err == nil {
		t.Fatal("NewRouter() error = nil, want missing-handler error")
	}
}

func TestNewRouterRejectsUnknownHandler(t *testing.T) {
	handlers := make(map[Operation]http.Handler, len(apiRoutes))
	for _, item := range apiRoutes[1:] {
		handlers[item.operation] = http.NotFoundHandler()
	}
	handlers[Operation("getDashboardDataStatus")] = http.NotFoundHandler()

	if _, err := NewRouter(handlers); err == nil {
		t.Fatal("NewRouter() error = nil, want unknown-operation error")
	}
}

func methodFromPattern(pattern string) string {
	for i := range pattern {
		if pattern[i] == ' ' {
			return pattern[:i]
		}
	}
	return ""
}

func pathFromPattern(pattern string) string {
	for i := range pattern {
		if pattern[i] == ' ' {
			return pattern[i+1:]
		}
	}
	return pattern
}
