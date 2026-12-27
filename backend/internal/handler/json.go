package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// APIError is the transport-safe error shape from the API response baseline.
type APIError struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	Details   []ErrorDetail `json:"details,omitempty"`
	RequestID string        `json:"requestId,omitempty"`
	Retryable *bool         `json:"retryable,omitempty"`
}

// ErrorDetail carries a safe, field-specific validation detail when allowed.
type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

type successEnvelope struct {
	Data any `json:"data"`
	Meta any `json:"meta,omitempty"`
}

type errorEnvelope struct {
	Error APIError `json:"error"`
}

var ErrInvalidJSONRequest = errors.New("JSON request is invalid")

// DecodeJSON decodes one JSON request body and rejects unknown fields or
// trailing JSON values. Endpoint-specific required fields and bounds remain
// the responsibility of the endpoint handler.
func DecodeJSON(r *http.Request, destination any) error {
	if r == nil || r.Body == nil {
		return ErrInvalidJSONRequest
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("decode JSON request: %w: %w", ErrInvalidJSONRequest, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return fmt.Errorf("%w: request must contain one value", ErrInvalidJSONRequest)
		}
		return fmt.Errorf("decode trailing JSON request data: %w: %w", ErrInvalidJSONRequest, err)
	}
	return nil
}

// WriteSuccess writes the common success envelope. A nil meta value is omitted.
func WriteSuccess(w http.ResponseWriter, status int, data, meta any) error {
	return writeJSON(w, status, successEnvelope{Data: data, Meta: meta})
}

// WriteError writes the common safe error envelope. Endpoint-specific status
// and code mapping must be supplied by the caller from the approved contract.
func WriteError(w http.ResponseWriter, status int, apiError APIError) error {
	if apiError.Code == "" || apiError.Message == "" {
		return errors.New("API error code and message are required")
	}
	// The response header is set by request tracing before any handler or limiter.
	// Use that same ID even when an endpoint supplies an older correlation value.
	if requestID := w.Header().Get("X-Request-ID"); requestID != "" {
		apiError.RequestID = requestID
	}
	if observer, ok := w.(interface{ RecordAPIError(string) }); ok {
		observer.RecordAPIError(apiError.Code)
	}
	return writeJSON(w, status, errorEnvelope{Error: apiError})
}

func writeJSON(w http.ResponseWriter, status int, value any) error {
	if status < 100 || status > 599 {
		return fmt.Errorf("invalid HTTP status code %d", status)
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return nil
	}
	body, err := json.Marshal(value)
	if err != nil {
		if observer, ok := w.(interface{ RecordFailureCategory(string) }); ok {
			observer.RecordFailureCategory("response_encode")
		}
		failureStatus, failure := NewInternalError("")
		// This fixed transport shape cannot contain an unencodable value.
		writeErr := WriteError(w, failureStatus, failure)
		return errors.Join(fmt.Errorf("encode JSON response: %w", err), writeErr)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	body = append(body, '\n')
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("write JSON response: %w", err)
	}
	return nil
}
