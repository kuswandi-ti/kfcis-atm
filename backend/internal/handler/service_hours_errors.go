package handler

import (
	"errors"
	"net/http"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

// NewServiceClosedError returns the approved response for a confirmed closed
// service. requestID is omitted when request-ID middleware did not supply it.
func NewServiceClosedError(requestID string) (int, APIError) {
	retryable := false
	return http.StatusForbidden, APIError{
		Code:      "SERVICE_CLOSED",
		Message:   "Layanan koperasi sedang tutup.",
		RequestID: requestID,
		Retryable: &retryable,
	}
}

// NewServiceUnavailableError returns the approved response when the latest
// Service Hours configuration cannot be obtained. requestID is omitted when
// request-ID middleware did not supply it.
func NewServiceUnavailableError(requestID string) (int, APIError) {
	retryable := true
	return http.StatusServiceUnavailable, APIError{
		Code:      "SERVICE_UNAVAILABLE",
		Message:   "Layanan sementara tidak tersedia. Silakan coba kembali nanti.",
		RequestID: requestID,
		Retryable: &retryable,
	}
}

// NewInvalidServiceHoursConfigurationError returns the fail-closed response
// for a configuration that was read but failed validation. Retryability is
// omitted because fixing the configuration requires an operational change.
func NewInvalidServiceHoursConfigurationError(requestID string) (int, APIError) {
	return http.StatusServiceUnavailable, APIError{
		Code:      "SERVICE_UNAVAILABLE",
		Message:   "Layanan sementara tidak tersedia. Silakan coba kembali nanti.",
		RequestID: requestID,
	}
}

// MapServiceHoursEvaluationError maps known service-hours configuration
// failures to the approved public response. Unknown errors remain unmapped
// for the caller's general internal-error handling.
func MapServiceHoursEvaluationError(err error, requestID string) (int, APIError, bool) {
	switch {
	case errors.Is(err, service.ErrServiceHoursUnknown):
		status, apiError := NewServiceUnavailableError(requestID)
		return status, apiError, true
	case errors.Is(err, service.ErrInvalidServiceHours):
		status, apiError := NewInvalidServiceHoursConfigurationError(requestID)
		return status, apiError, true
	default:
		return 0, APIError{}, false
	}
}
