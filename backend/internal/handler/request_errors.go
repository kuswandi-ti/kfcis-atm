package handler

import (
	"errors"
	"net/http"
)

// NewInvalidRequestError returns the approved response for malformed request
// syntax, unsupported enum values, or request structure errors.
func NewInvalidRequestError(requestID string) (int, APIError) {
	return http.StatusBadRequest, APIError{
		Code:      "INVALID_REQUEST",
		Message:   "Permintaan tidak valid.",
		RequestID: requestID,
	}
}

// NewValidationError returns the approved response for a well-formed request
// whose values violate an input or business validation rule.
func NewValidationError(requestID string) (int, APIError) {
	return http.StatusUnprocessableEntity, APIError{
		Code:      "VALIDATION_ERROR",
		Message:   "Data yang Anda masukkan tidak valid.",
		RequestID: requestID,
	}
}

// MapRequestInputError applies the approved request-format versus
// value-validation distinction. Unknown errors remain available to the
// caller's domain or internal-error mapping.
func MapRequestInputError(err error, requestID string) (int, APIError, bool) {
	switch {
	case errors.Is(err, ErrInvalidJSONRequest), errors.Is(err, ErrInvalidPaginationQuery), errors.Is(err, ErrInvalidEnumParameter):
		status, apiError := NewInvalidRequestError(requestID)
		return status, apiError, true
	case errors.Is(err, ErrPaginationPageSizeOutOfRange):
		status, apiError := NewValidationError(requestID)
		return status, apiError, true
	default:
		return 0, APIError{}, false
	}
}
