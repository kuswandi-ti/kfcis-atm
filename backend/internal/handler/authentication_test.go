package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

type startHandlerStub struct {
	nik, password string
	err           error
}

func (s *startHandlerStub) Start(_ context.Context, nik, password string, _ time.Time) (service.ActivationStartResult, error) {
	s.nik = nik
	s.password = password
	if s.err != nil {
		return service.ActivationStartResult{}, s.err
	}
	return service.ActivationStartResult{ActivationID: "id", ActivationCredential: "credential"}, nil
}

type verifyHandlerStub struct {
	id, token, otp string
	err            error
}

type refreshHandlerStub struct{ err error }

func (s refreshHandlerStub) Refresh(context.Context, string, time.Time) (service.IssuedSessionTokens, error) {
	return service.IssuedSessionTokens{}, s.err
}

func TestAuthenticationFailuresDoNotExposeInternalErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"unknown member", domain.ErrInvalidCredentials, 401, "INVALID_CREDENTIALS"},
		{"inactive member", domain.ErrMemberInactive, 403, "MEMBER_INACTIVE"},
		{"database failure", errors.New("synthetic internal database diagnostic"), 503, "SERVICE_UNAVAILABLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &Authentication{StartService: &startHandlerStub{err: tc.err}}
			w := httptest.NewRecorder()
			h.Start(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"nik":"synthetic","temporaryPassword":"synthetic"}`)))
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) || strings.Contains(w.Body.String(), "synthetic internal database diagnostic") {
				t.Fatalf("unexpected response: status=%d", w.Code)
			}
		})
	}
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrSessionInvalid, 401, "SESSION_INVALID"},
		{errors.New("synthetic internal database diagnostic"), 503, "SERVICE_UNAVAILABLE"},
	} {
		h := &Authentication{RefreshService: refreshHandlerStub{err: tc.err}}
		w := httptest.NewRecorder()
		h.Refresh(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"refreshToken":"synthetic"}`)))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) || strings.Contains(w.Body.String(), "synthetic internal database diagnostic") {
			t.Fatalf("unexpected refresh response: status=%d", w.Code)
		}
	}
}

func TestAuthenticationSecurityErrorMappingAndRateLimitAudit(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"not prepared", domain.ErrActivationNotPrepared, 422, "VALIDATION_ERROR"},
		{"wrong password", domain.ErrActivationPasswordInvalid, 401, "INVALID_CREDENTIALS"},
		{"locked account", domain.ErrAccountLocked, 403, "ACCESS_DENIED"},
		{"expired activation credential", domain.ErrActivationCredentialInvalid, 401, "SESSION_INVALID"},
		{"device limit", domain.ErrDeviceLimit, 409, "DEVICE_LIMIT_EXCEEDED"},
		{"email mismatch", domain.ErrActivationEmailMismatch, 422, "VALIDATION_ERROR"},
		{"duplicate email", domain.ErrActivationEmailDuplicate, 422, "VALIDATION_ERROR"},
		{"unknown device", domain.ErrDeviceNotFound, 404, "RESOURCE_NOT_FOUND"},
		{"closed service", service.ErrLoginServiceClosed, 403, "SERVICE_CLOSED"},
		{"unavailable service hours", service.ErrServiceHoursUnknown, 503, "SERVICE_UNAVAILABLE"},
		{"unactivated account", domain.ErrAccountNotActivated, 422, "VALIDATION_ERROR"},
		{"invalid OTP", service.ErrOTPInvalid, 422, "VALIDATION_ERROR"},
		{"rate limited", service.ErrOTPResendLimited, 429, "RATE_LIMIT_EXCEEDED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			audit := &auditStub{}
			h := &Authentication{Audit: audit}
			w := httptest.NewRecorder()
			h.writeFailure(w, httptest.NewRequest(http.MethodPost, "/", nil), tc.err)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) {
				t.Fatalf("unexpected response status=%d", w.Code)
			}
			if errors.Is(tc.err, service.ErrOTPResendLimited) && audit.calls != 1 {
				t.Fatal("rate-limit rejection was not audited")
			}
		})
	}
	audit := &auditStub{err: errors.New("internal audit failure")}
	h := &Authentication{Audit: audit}
	w := httptest.NewRecorder()
	h.writeFailure(w, httptest.NewRequest(http.MethodPost, "/", nil), service.ErrOTPResendLimited)
	if w.Code != 503 || strings.Contains(w.Body.String(), "internal audit failure") {
		t.Fatal("audit failure did not fail closed")
	}
}

func (s *verifyHandlerStub) Verify(_ context.Context, id, token, otp string, _ time.Time) error {
	s.id = id
	s.token = token
	s.otp = otp
	return s.err
}

func TestStartActivationRequiresTemporaryPassword(t *testing.T) {
	stub := &startHandlerStub{}
	h := &Authentication{StartService: stub}
	for _, tc := range []struct {
		body   string
		status int
	}{{`{"nik":"synthetic"}`, 422}, {`{"nik":"synthetic","temporaryPassword":"temporary"}`, 200}, {`{"nik":"synthetic","temporaryPassword":"temporary","unknown":true}`, 400}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		h.Start(w, r)
		if w.Code != tc.status {
			t.Fatalf("status=%d want=%d", w.Code, tc.status)
		}
	}
	if stub.nik != "synthetic" || stub.password != "temporary" {
		t.Fatal("request fields were not passed to service")
	}
	stub.err = domain.ErrActivationPasswordInvalid
	w := httptest.NewRecorder()
	h.Start(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"nik":"synthetic","temporaryPassword":"bad"}`)))
	if w.Code != 401 || !strings.Contains(w.Body.String(), "INVALID_CREDENTIALS") {
		t.Fatal("wrong temporary password was not rejected")
	}
}

func TestVerifyActivationOTPRequiresCredential(t *testing.T) {
	stub := &verifyHandlerStub{}
	h := &Authentication{OTPVerifier: stub}
	id := "623e4567-e89b-42d3-a456-426614174000"
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"otp":"001234"}`))
	r.SetPathValue("activationId", id)
	w := httptest.NewRecorder()
	h.VerifyOTP(w, r)
	if w.Code != 401 {
		t.Fatal("missing activation credential accepted")
	}
	r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"otp":"001234"}`))
	r.SetPathValue("activationId", id)
	r.Header.Set("Authorization", "Activation synthetic-token")
	w = httptest.NewRecorder()
	h.VerifyOTP(w, r)
	if w.Code != 200 || stub.id != id || stub.token != "synthetic-token" || stub.otp != "001234" {
		t.Fatal("valid OTP request was not forwarded")
	}
	var body map[string]any
	if json.Unmarshal(w.Body.Bytes(), &body) != nil || body["data"] != nil {
		t.Fatal("unexpected OTP response")
	}
	stub.err = errors.New("database unavailable")
	r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"otp":"001234"}`))
	r.SetPathValue("activationId", id)
	r.Header.Set("Authorization", "Activation synthetic-token")
	w = httptest.NewRecorder()
	h.VerifyOTP(w, r)
	if w.Code != 503 || strings.Contains(w.Body.String(), "database unavailable") {
		t.Fatal("internal error exposed")
	}
}
