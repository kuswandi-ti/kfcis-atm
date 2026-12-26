package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

func TestServiceHoursErrorResponses(t *testing.T) {
	tests := []struct {
		name          string
		newError      func(string) (int, APIError)
		wantStatus    int
		wantCode      string
		wantMessage   string
		wantRetryable bool
	}{
		{
			name:          "service closed",
			newError:      NewServiceClosedError,
			wantStatus:    http.StatusForbidden,
			wantCode:      "SERVICE_CLOSED",
			wantMessage:   "Layanan koperasi sedang tutup.",
			wantRetryable: false,
		},
		{
			name:          "service unavailable",
			newError:      NewServiceUnavailableError,
			wantStatus:    http.StatusServiceUnavailable,
			wantCode:      "SERVICE_UNAVAILABLE",
			wantMessage:   "Layanan sementara tidak tersedia. Silakan coba kembali nanti.",
			wantRetryable: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, apiError := test.newError("request-123")
			if status != test.wantStatus {
				t.Fatalf("status = %d, want %d", status, test.wantStatus)
			}
			if apiError.Code != test.wantCode || apiError.Message != test.wantMessage || apiError.RequestID != "request-123" {
				t.Fatalf("APIError = %#v", apiError)
			}
			if apiError.Retryable == nil || *apiError.Retryable != test.wantRetryable {
				t.Fatalf("Retryable = %v, want %t", apiError.Retryable, test.wantRetryable)
			}

			response := httptest.NewRecorder()
			if err := WriteError(response, status, apiError); err != nil {
				t.Fatalf("WriteError() error = %v", err)
			}
			var body struct {
				Error APIError `json:"error"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if response.Code != test.wantStatus || body.Error.Code != test.wantCode || body.Error.RequestID != "request-123" {
				t.Fatalf("response status/body = %d/%#v", response.Code, body.Error)
			}
		})
	}
}

func TestServiceHoursErrorResponseOmitsMissingRequestID(t *testing.T) {
	_, apiError := NewServiceClosedError("")
	response := httptest.NewRecorder()
	if err := WriteError(response, http.StatusForbidden, apiError); err != nil {
		t.Fatalf("WriteError() error = %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	errorObject := body["error"].(map[string]any)
	if _, exists := errorObject["requestId"]; exists {
		t.Fatal("requestId was emitted without middleware value")
	}
}

func TestMapServiceHoursEvaluationError(t *testing.T) {
	tests := []struct {
		name         string
		serviceError error
		wantMapped   bool
		wantStatus   int
		wantCode     string
		wantRetry    *bool
	}{
		{
			name:         "configuration unavailable",
			serviceError: service.ErrServiceHoursUnknown,
			wantMapped:   true,
			wantStatus:   http.StatusServiceUnavailable,
			wantCode:     "SERVICE_UNAVAILABLE",
			wantRetry:    boolPointer(true),
		},
		{
			name:         "configuration invalid",
			serviceError: service.ErrInvalidServiceHours,
			wantMapped:   true,
			wantStatus:   http.StatusServiceUnavailable,
			wantCode:     "SERVICE_UNAVAILABLE",
		},
		{
			name:         "unrecognized error",
			serviceError: errors.New("unmapped failure"),
			wantMapped:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, apiError, mapped := MapServiceHoursEvaluationError(test.serviceError, "request-789")
			if mapped != test.wantMapped {
				t.Fatalf("mapped = %t, want %t", mapped, test.wantMapped)
			}
			if !mapped {
				return
			}
			if status != test.wantStatus || apiError.Code != test.wantCode || apiError.RequestID != "request-789" {
				t.Fatalf("mapping = %d, %#v", status, apiError)
			}
			if test.wantRetry == nil {
				if apiError.Retryable != nil {
					t.Fatalf("Retryable = %v, want omitted", apiError.Retryable)
				}
			} else if apiError.Retryable == nil || *apiError.Retryable != *test.wantRetry {
				t.Fatalf("Retryable = %v, want %t", apiError.Retryable, *test.wantRetry)
			}
		})
	}
}

func boolPointer(value bool) *bool {
	return &value
}
