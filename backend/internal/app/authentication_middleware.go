package app

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/handler"
)

type accessSessionValidator interface {
	Validate(context.Context, string, time.Time) (domain.CurrentSession, error)
}

type authenticatedSessionKey struct{}

// protectDevelopmentBearerOperations applies the OpenAPI Bearer policy only to
// operations actually composed by the Development authentication module.
func protectDevelopmentBearerOperations(operations map[Operation]http.Handler, validator accessSessionValidator) error {
	for _, operation := range []Operation{
		OperationLogoutCurrentSession, OperationValidateCurrentSession,
		OperationGetActiveDevices, OperationLogoutDevice, OperationLogoutOtherDevices,
		OperationGetDeviceSessionStatus, OperationChangePassword,
	} {
		wrapped, err := BearerAuthentication(operations[operation], validator)
		if err != nil {
			return err
		}
		operations[operation] = wrapped
	}
	return nil
}

func AuthenticatedSession(ctx context.Context) (domain.CurrentSession, bool) {
	session, ok := ctx.Value(authenticatedSessionKey{}).(domain.CurrentSession)
	return session, ok
}

func BearerAuthentication(next http.Handler, validator accessSessionValidator) (http.Handler, error) {
	if next == nil || validator == nil {
		return nil, errors.New("bearer authentication requires handler and validator")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.Header.Values("Authorization")
		parts := []string{}
		if len(values) == 1 {
			parts = strings.Fields(values[0])
		}
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			writeSessionInvalid(w)
			return
		}
		session, err := validator.Validate(r.Context(), parts[1], time.Now())
		if err != nil {
			if errors.Is(err, domain.ErrSessionInvalid) {
				writeSessionInvalid(w)
			} else if errors.Is(err, domain.ErrMemberInactive) {
				retryable := false
				_ = handler.WriteFailure(w, err, http.StatusForbidden, handler.APIError{Code: "MEMBER_INACTIVE", Message: "Keanggotaan Anda tidak aktif.", Retryable: &retryable})
			} else {
				status, value := handler.NewServiceUnavailableError("")
				_ = handler.WriteFailure(w, err, status, value)
			}
			return
		}
		ctx := context.WithValue(r.Context(), authenticatedSessionKey{}, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	}), nil
}

func writeSessionInvalid(w http.ResponseWriter) {
	retryable := false
	_ = handler.WriteError(w, http.StatusUnauthorized, handler.APIError{Code: "SESSION_INVALID", Message: "Sesi tidak valid. Silakan mulai kembali.", Retryable: &retryable})
}
