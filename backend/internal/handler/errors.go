package handler

import (
	"context"
	"errors"
	"net/http"

	mssql "github.com/microsoft/go-mssqldb"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

// NewInternalError uses the current OpenAPI error contract, including its safe
// message. Raw causes and panic details never become response fields.
func NewInternalError(requestID string) (int, APIError) {
	retryable := true
	return http.StatusInternalServerError, APIError{Code: "INTERNAL_ERROR",
		Message: "Terjadi kesalahan pada sistem. Silakan coba kembali nanti.", RequestID: requestID, Retryable: &retryable}
}

// WriteFailure preserves an approved mapping and records only a safe technical
// category. The outer request boundary emits the failure once.
func WriteFailure(w http.ResponseWriter, cause error, status int, value APIError) error {
	if status >= http.StatusInternalServerError {
		if observer, ok := w.(interface{ RecordFailureCategory(string) }); ok {
			observer.RecordFailureCategory(failureCategory(cause))
		}
	}
	return WriteError(w, status, value)
}

func failureCategory(err error) string {
	var sqlError mssql.Error
	var sqlErrorPointer *mssql.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.As(err, &sqlError), errors.As(err, &sqlErrorPointer):
		return "database"
	default:
		return "technical"
	}
}

// MapAuthenticationError centralizes the established authentication mappings.
// Auditing a rate-limit rejection remains the caller's application operation.
func MapAuthenticationError(err error) (int, APIError) {
	retryable := false
	switch {
	case errors.Is(err, domain.ErrActivationNotPrepared):
		return http.StatusUnprocessableEntity, APIError{Code: "VALIDATION_ERROR", Message: "Akun Anda belum terdaftar untuk aktivasi Mobile App. Silakan hubungi pengurus koperasi.", Retryable: &retryable}
	case errors.Is(err, domain.ErrInvalidCredentials), errors.Is(err, domain.ErrActivationPasswordInvalid):
		return http.StatusUnauthorized, APIError{Code: "INVALID_CREDENTIALS", Message: "Identitas atau kata sandi tidak valid.", Retryable: &retryable}
	case errors.Is(err, domain.ErrAccountLocked):
		return http.StatusForbidden, APIError{Code: "ACCESS_DENIED", Message: "Akun Anda terkunci sementara. Silakan coba kembali setelah masa kunci berakhir.", Retryable: &retryable}
	case errors.Is(err, domain.ErrSessionInvalid), errors.Is(err, domain.ErrActivationCredentialInvalid):
		return http.StatusUnauthorized, APIError{Code: "SESSION_INVALID", Message: "Sesi tidak valid. Silakan mulai kembali.", Retryable: &retryable}
	case errors.Is(err, domain.ErrMemberInactive):
		return http.StatusForbidden, APIError{Code: "MEMBER_INACTIVE", Message: "Keanggotaan Anda tidak aktif.", Retryable: &retryable}
	case errors.Is(err, domain.ErrDeviceLimit):
		return http.StatusConflict, APIError{Code: "DEVICE_LIMIT_EXCEEDED", Message: "Batas perangkat aktif telah tercapai. Keluar dari salah satu perangkat terlebih dahulu.", Retryable: &retryable}
	case errors.Is(err, domain.ErrActivationEmailMismatch):
		return http.StatusUnprocessableEntity, APIError{Code: "VALIDATION_ERROR", Message: "Email yang Anda masukkan tidak cocok dengan NIK Anggota. Silakan periksa kembali atau hubungi pengurus koperasi.", Retryable: &retryable}
	case errors.Is(err, domain.ErrActivationEmailDuplicate):
		return http.StatusUnprocessableEntity, APIError{Code: "VALIDATION_ERROR", Message: "Email tidak dapat digunakan untuk aktivasi akun karena sudah digunakan anggota lain. Silakan hubungi pengurus koperasi.", Retryable: &retryable}
	case errors.Is(err, domain.ErrDeviceNotFound):
		return http.StatusNotFound, APIError{Code: "RESOURCE_NOT_FOUND", Message: "Data yang diminta tidak ditemukan.", Retryable: &retryable}
	case errors.Is(err, service.ErrLoginServiceClosed):
		return NewServiceClosedError("")
	case errors.Is(err, service.ErrServiceHoursUnknown), errors.Is(err, service.ErrInvalidServiceHours):
		return NewServiceUnavailableError("")
	case errors.Is(err, service.ErrOTPResendLimited):
		retryable = true
		return http.StatusTooManyRequests, APIError{Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak permintaan. Silakan coba kembali nanti.", Retryable: &retryable}
	case errors.Is(err, domain.ErrAccountNotActivated):
		return http.StatusUnprocessableEntity, APIError{Code: "VALIDATION_ERROR", Message: "Akun belum diaktivasi atau email belum diverifikasi.", Retryable: &retryable}
	case errors.Is(err, service.ErrActivationIssueRejected), errors.Is(err, service.ErrOTPInvalid), errors.Is(err, service.ErrActivationPasswordInvalid), errors.Is(err, service.ErrLoginInputInvalid), errors.Is(err, domain.ErrActivationPrerequisite), errors.Is(err, domain.ErrAlreadyActivated), errors.Is(err, domain.ErrCannotRevokeCurrent):
		return NewValidationError("")
	default:
		return NewServiceUnavailableError("")
	}
}

// MapPasswordManagementError retains the password flows' distinct credential
// messages and anti-enumeration behavior while sharing the transport boundary.
func MapPasswordManagementError(err error) (int, APIError) {
	retryable := false
	switch {
	case errors.Is(err, domain.ErrPasswordManagementInvalid), errors.Is(err, service.ErrPasswordPolicy), errors.Is(err, service.ErrPasswordConfirmation), errors.Is(err, domain.ErrPasswordUnchanged):
		return NewValidationError("")
	case errors.Is(err, domain.ErrPasswordCurrentInvalid), errors.Is(err, domain.ErrPasswordResetTokenInvalid), errors.Is(err, domain.ErrSessionInvalid):
		return http.StatusUnauthorized, APIError{Code: "INVALID_CREDENTIALS", Message: "Kredensial tidak valid atau telah kedaluwarsa.", Retryable: &retryable}
	case errors.Is(err, domain.ErrMemberInactive):
		return http.StatusForbidden, APIError{Code: "MEMBER_INACTIVE", Message: "Keanggotaan Anda tidak aktif.", Retryable: &retryable}
	case errors.Is(err, domain.ErrPasswordResetRateLimited):
		retryable = true
		return http.StatusTooManyRequests, APIError{Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak permintaan. Silakan coba kembali nanti.", Retryable: &retryable}
	default:
		return NewServiceUnavailableError("")
	}
}
