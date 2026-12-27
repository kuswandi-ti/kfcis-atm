package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type passwordChangerFake struct {
	called bool
	err    error
}

func (f *passwordChangerFake) Change(context.Context, string, string, string, string, time.Time) error {
	f.called = true
	return f.err
}

type passwordResetterFake struct {
	requestCalled  bool
	validateCalled bool
	statusCalled   bool
	completeCalled bool
	err            error
}

func (f *passwordResetterFake) Request(context.Context, string, time.Time) error {
	f.requestCalled = true
	return f.err
}
func (f *passwordResetterFake) Validate(context.Context, string, time.Time) error {
	f.validateCalled = true
	return f.err
}
func (f *passwordResetterFake) Status(context.Context, string, string, time.Time) (domain.PasswordResetStatus, error) {
	f.statusCalled = true
	return domain.PasswordResetStatus{Status: "completed"}, f.err
}
func (f *passwordResetterFake) Complete(context.Context, string, string, string, time.Time) error {
	f.completeCalled = true
	return f.err
}

func TestPasswordManagementRequestResetUsesGenericSuccess(t *testing.T) {
	resetter := &passwordResetterFake{}
	handler := &PasswordManagement{Changer: &passwordChangerFake{}, Resetter: resetter}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/password-resets", strings.NewReader(`{"email":"member@example.invalid"}`))
	response := httptest.NewRecorder()
	handler.RequestReset(response, request)
	if response.Code != http.StatusOK || !resetter.requestCalled {
		t.Fatalf("RequestReset() status=%d called=%t", response.Code, resetter.requestCalled)
	}
	if strings.Contains(response.Body.String(), "member@example.invalid") || strings.Contains(response.Body.String(), "token") {
		t.Fatalf("generic reset response exposed account or token data: %s", response.Body.String())
	}
}

func TestPasswordManagementValidateRequiresMatchingHeaderAndBodyToken(t *testing.T) {
	resetter := &passwordResetterFake{}
	handler := &PasswordManagement{Changer: &passwordChangerFake{}, Resetter: resetter}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/password-resets/validate-token", strings.NewReader(`{"token":"different"}`))
	request.Header.Set("Authorization", "PasswordReset synthetic-token")
	response := httptest.NewRecorder()
	handler.ValidateResetToken(response, request)
	if response.Code != http.StatusUnprocessableEntity || resetter.validateCalled {
		t.Fatalf("mismatched token status=%d validateCalled=%t", response.Code, resetter.validateCalled)
	}
}

func TestPasswordManagementCompleteResetUsesPasswordResetScheme(t *testing.T) {
	resetter := &passwordResetterFake{}
	handler := &PasswordManagement{Changer: &passwordChangerFake{}, Resetter: resetter}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/password-resets/complete", strings.NewReader(`{"token":"synthetic-token","newPassword":"password123","confirmPassword":"password123"}`))
	request.Header.Set("Authorization", "PasswordReset synthetic-token")
	response := httptest.NewRecorder()
	handler.CompleteReset(response, request)
	if response.Code != http.StatusOK || !resetter.completeCalled {
		t.Fatalf("CompleteReset() status=%d called=%t", response.Code, resetter.completeCalled)
	}
}

func TestPasswordManagementChangeRequiresBearer(t *testing.T) {
	changer := &passwordChangerFake{}
	handler := &PasswordManagement{Changer: changer, Resetter: &passwordResetterFake{}}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/account/password", strings.NewReader(`{"currentPassword":"current123","newPassword":"newpass123","confirmPassword":"newpass123"}`))
	response := httptest.NewRecorder()
	handler.Change(response, request)
	if response.Code != http.StatusUnauthorized || changer.called {
		t.Fatalf("Change() status=%d called=%t", response.Code, changer.called)
	}
}
