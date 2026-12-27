package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mssql "github.com/microsoft/go-mssqldb"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

func TestCentralizedMappingsPreserveFlowSpecificCredentialsAndFailures(t *testing.T) {
	for _, tc := range []struct {
		cause    error
		mapError func(error) (int, APIError)
		status   int
		code     string
	}{
		{domain.ErrSessionInvalid, MapAuthenticationError, 401, "SESSION_INVALID"},
		{domain.ErrSessionInvalid, MapPasswordManagementError, 401, "INVALID_CREDENTIALS"},
		{domain.ErrPasswordCurrentInvalid, MapPasswordManagementError, 401, "INVALID_CREDENTIALS"},
		{domain.ErrPasswordResetTokenInvalid, MapPasswordManagementError, 401, "INVALID_CREDENTIALS"},
		{domain.ErrMemberInactive, MapAuthenticationError, 403, "MEMBER_INACTIVE"},
		{domain.ErrMemberInactive, MapPasswordManagementError, 403, "MEMBER_INACTIVE"},
		{domain.ErrPasswordUnchanged, MapPasswordManagementError, 422, "VALIDATION_ERROR"},
		{domain.ErrPasswordManagementInvalid, MapPasswordManagementError, 422, "VALIDATION_ERROR"},
		{service.ErrPasswordPolicy, MapPasswordManagementError, 422, "VALIDATION_ERROR"},
		{service.ErrPasswordConfirmation, MapPasswordManagementError, 422, "VALIDATION_ERROR"},
		{domain.ErrPasswordResetRateLimited, MapPasswordManagementError, 429, "RATE_LIMIT_EXCEEDED"},
		{service.ErrOTPResendLimited, MapAuthenticationError, 429, "RATE_LIMIT_EXCEEDED"},
		{context.DeadlineExceeded, MapAuthenticationError, 503, "SERVICE_UNAVAILABLE"},
		{context.DeadlineExceeded, MapPasswordManagementError, 503, "SERVICE_UNAVAILABLE"},
		{mssql.Error{Message: "sensitive SQL"}, MapAuthenticationError, 503, "SERVICE_UNAVAILABLE"},
		{mssql.Error{Message: "sensitive SQL"}, MapPasswordManagementError, 503, "SERVICE_UNAVAILABLE"},
	} {
		status, value := tc.mapError(fmt.Errorf("internal context: %w", tc.cause))
		if status != tc.status || value.Code != tc.code || strings.Contains(value.Message, "sensitive SQL") || strings.Contains(value.Message, "internal context") {
			t.Fatalf("mapping = %d %s, want %d %s", status, value.Code, tc.status, tc.code)
		}
	}
}

func TestTechnicalClassificationDoesNotSerializeCauses(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{context.DeadlineExceeded, "timeout"},
		{context.Canceled, "canceled"},
		{mssql.Error{Message: "private"}, "database"},
		{&mssql.Error{Message: "private"}, "database"},
		{errors.New("private"), "technical"},
	} {
		if got := failureCategory(fmt.Errorf("context: %w", tc.err)); got != tc.want {
			t.Fatalf("category = %s, want %s", got, tc.want)
		}
	}
}

func TestEncodingFailureCannotBecomeEmptySuccessfulResponse(t *testing.T) {
	w := httptest.NewRecorder()
	w.Header().Set("X-Request-ID", "721b5492-98d1-4d85-bd96-8c7e813c9082")
	err := WriteSuccess(w, http.StatusOK, make(chan string), nil)
	if err == nil || w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), `"code":"INTERNAL_ERROR"`) || !strings.Contains(w.Body.String(), w.Header().Get("X-Request-ID")) {
		t.Fatal("unencodable data must produce an internal error, not an empty success")
	}
	if strings.Contains(w.Body.String(), "chan") || strings.Contains(w.Body.String(), "unsupported") {
		t.Fatal("serialization diagnostics escaped to the client")
	}
}

func TestAuthenticationMappingPrecedenceDoesNotAddRateAuditSideEffects(t *testing.T) {
	audit := &auditStub{}
	h := &Authentication{Audit: audit}
	w := httptest.NewRecorder()
	h.writeFailure(w, httptest.NewRequest(http.MethodPost, "/", nil), errors.Join(domain.ErrInvalidCredentials, service.ErrOTPResendLimited))
	if w.Code != http.StatusUnauthorized || audit.calls != 0 {
		t.Fatal("moving the mapping changed the selected failure or audit side effect")
	}
}
