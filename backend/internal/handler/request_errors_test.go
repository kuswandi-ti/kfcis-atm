package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestErrorResponses(t *testing.T) {
	tests := []struct {
		name        string
		newError    func(string) (int, APIError)
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		{
			name:        "invalid request",
			newError:    NewInvalidRequestError,
			wantStatus:  http.StatusBadRequest,
			wantCode:    "INVALID_REQUEST",
			wantMessage: "Permintaan tidak valid.",
		},
		{
			name:        "validation error",
			newError:    NewValidationError,
			wantStatus:  http.StatusUnprocessableEntity,
			wantCode:    "VALIDATION_ERROR",
			wantMessage: "Data yang Anda masukkan tidak valid.",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, apiError := test.newError("request-456")
			if status != test.wantStatus || apiError.Code != test.wantCode || apiError.Message != test.wantMessage || apiError.RequestID != "request-456" {
				t.Fatalf("error response = %d, %#v", status, apiError)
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
			if response.Code != test.wantStatus || body.Error.Code != test.wantCode || body.Error.RequestID != "request-456" {
				t.Fatalf("response status/body = %d/%#v", response.Code, body.Error)
			}
		})
	}
}

func TestMapRequestInputError(t *testing.T) {
	tests := []struct {
		name       string
		inputError error
		wantMapped bool
		wantStatus int
		wantCode   string
	}{
		{name: "malformed JSON", inputError: ErrInvalidJSONRequest, wantMapped: true, wantStatus: http.StatusBadRequest, wantCode: "INVALID_REQUEST"},
		{name: "malformed pagination", inputError: ErrInvalidPaginationQuery, wantMapped: true, wantStatus: http.StatusBadRequest, wantCode: "INVALID_REQUEST"},
		{name: "unknown enum", inputError: ErrInvalidEnumParameter, wantMapped: true, wantStatus: http.StatusBadRequest, wantCode: "INVALID_REQUEST"},
		{name: "page size outside bounds", inputError: ErrPaginationPageSizeOutOfRange, wantMapped: true, wantStatus: http.StatusUnprocessableEntity, wantCode: "VALIDATION_ERROR"},
		{name: "unknown error", inputError: errors.New("unknown"), wantMapped: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, apiError, mapped := MapRequestInputError(test.inputError, "request-999")
			if mapped != test.wantMapped {
				t.Fatalf("mapped = %t, want %t", mapped, test.wantMapped)
			}
			if mapped && (status != test.wantStatus || apiError.Code != test.wantCode || apiError.RequestID != "request-999") {
				t.Fatalf("mapping = %d, %#v", status, apiError)
			}
		})
	}
}
