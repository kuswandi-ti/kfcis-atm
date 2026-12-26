package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONAcceptsKnownFields(t *testing.T) {
	var request struct {
		Year int `json:"year"`
	}
	if err := DecodeJSON(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"year":2026}`)), &request); err != nil {
		t.Fatalf("DecodeJSON() error = %v", err)
	}
	if request.Year != 2026 {
		t.Fatalf("year = %d, want 2026", request.Year)
	}
}

func TestDecodeJSONRejectsUnknownAndTrailingValues(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "unknown field", body: `{"year":2026,"extra":true}`},
		{name: "trailing value", body: `{"year":2026} {"year":2027}`},
		{name: "malformed JSON", body: `{"year":`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var request struct {
				Year int `json:"year"`
			}
			if err := DecodeJSON(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body)), &request); err == nil {
				t.Fatal("DecodeJSON() error = nil, want validation error")
			}
		})
	}
}

func TestWriteSuccessUsesEnvelopeAndOmitsNilMeta(t *testing.T) {
	response := httptest.NewRecorder()
	if err := WriteSuccess(response, http.StatusOK, map[string]any{"items": []string{}}, nil); err != nil {
		t.Fatalf("WriteSuccess() error = %v", err)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("data = %#v, want object", body["data"])
	}
	items, ok := data["items"].([]any)
	if !ok || len(items) != 0 {
		t.Fatalf("items = %#v, want empty array", data["items"])
	}
	if _, ok := body["meta"]; ok {
		t.Fatalf("meta unexpectedly present: %#v", body["meta"])
	}
}

func TestWriteErrorUsesSafeEnvelope(t *testing.T) {
	response := httptest.NewRecorder()
	retryable := true
	apiError := APIError{
		Code:      "VALIDATION_ERROR",
		Message:   "Data yang Anda masukkan tidak valid.",
		RequestID: "request-1",
		Retryable: &retryable,
	}
	if err := WriteError(response, http.StatusUnprocessableEntity, apiError); err != nil {
		t.Fatalf("WriteError() error = %v", err)
	}
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", response.Code)
	}
	var body struct {
		Error APIError `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.Code != apiError.Code || body.Error.Message != apiError.Message || body.Error.RequestID != apiError.RequestID {
		t.Fatalf("error = %#v, want %#v", body.Error, apiError)
	}
}
