package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type issueEndpointStub struct {
	calls  int
	resend bool
	err    error
}

func (s *issueEndpointStub) Issue(_ context.Context, _ string, _ string, _ string, _ string, resend bool) error {
	s.calls++
	s.resend = resend
	return s.err
}

type completeEndpointStub struct {
	calls int
	err   error
}

func (s *completeEndpointStub) Complete(_ context.Context, _ string, _ string, _, _ string, _ time.Time) error {
	s.calls++
	return s.err
}

type statusEndpointStub struct{ err error }

func (s statusEndpointStub) Status(context.Context, string, string, time.Time) (string, error) {
	return "InProgress", s.err
}

func TestActivationEndpointsValidateAuthorizationAndRequests(t *testing.T) {
	const id = "623e4567-e89b-42d3-a456-426614174000"
	for _, tc := range []struct {
		name string
		id   string
		auth string
		body string
		want int
	}{
		{"invalid id", "invalid", "Activation token", `{"email":"test@example.invalid","temporaryPassword":"test"}`, 422},
		{"missing credential", id, "", `{"email":"test@example.invalid","temporaryPassword":"test"}`, 401},
		{"unknown field", id, "Activation token", `{"email":"test@example.invalid","temporaryPassword":"test","extra":true}`, 400},
		{"missing password", id, "Activation token", `{"email":"test@example.invalid"}`, 422},
		{"valid", id, "Activation token", `{"email":"test@example.invalid","temporaryPassword":"test"}`, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &issueEndpointStub{}
			h := &Authentication{OTPIssuer: stub}
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			r.SetPathValue("activationId", tc.id)
			if tc.auth != "" {
				r.Header.Set("Authorization", tc.auth)
			}
			w := httptest.NewRecorder()
			h.SubmitEmail(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d", w.Code, tc.want)
			}
			if (stub.calls == 1) != (tc.want == 200) {
				t.Fatal("invalid request reached issuer")
			}
		})
	}
	issue := &issueEndpointStub{}
	complete := &completeEndpointStub{}
	h := &Authentication{OTPIssuer: issue, CompleteService: complete, StatusService: statusEndpointStub{}}
	request := func(body string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		r.SetPathValue("activationId", id)
		r.Header.Set("Authorization", "Activation token")
		return r
	}
	w := httptest.NewRecorder()
	h.ResendOTP(w, request(""))
	if w.Code != 200 || !issue.resend {
		t.Fatal("resend not forwarded")
	}
	w = httptest.NewRecorder()
	h.ActivationStatus(w, request(""))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "InProgress") {
		t.Fatal("activation status missing")
	}
	w = httptest.NewRecorder()
	h.Complete(w, request(`{"newPassword":"testpass1","confirmPassword":"testpass1"}`))
	if w.Code != 200 || complete.calls != 1 {
		t.Fatal("completion not forwarded")
	}
	complete.err = domain.ErrActivationPrerequisite
	w = httptest.NewRecorder()
	h.Complete(w, request(`{"newPassword":"testpass1","confirmPassword":"testpass1"}`))
	if w.Code != 422 {
		t.Fatal("unverified activation was not rejected")
	}
	issue.err = errors.New("internal synthetic failure")
	w = httptest.NewRecorder()
	h.ResendOTP(w, request(""))
	if w.Code != 503 || strings.Contains(w.Body.String(), "internal synthetic failure") {
		t.Fatal("issuer failure exposed")
	}
}
