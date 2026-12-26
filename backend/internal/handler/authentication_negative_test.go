package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestErrorEnvelopeUsesResponseCorrelation(t *testing.T) {
	const id = "721b5492-98d1-4d85-bd96-8c7e813c9082"
	for _, previous := range []string{"", "older-correlation"} {
		w := httptest.NewRecorder()
		w.Header().Set("X-Request-ID", id)
		if err := WriteError(w, 503, APIError{Code: "SERVICE_UNAVAILABLE", Message: "Unavailable", RequestID: previous}); err != nil {
			t.Fatal(err)
		}
		var body errorEnvelope
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Error.RequestID != id || w.Header().Get("X-Request-ID") != id {
			t.Fatal("error correlation differs from response header")
		}
	}
}

func TestActivationEndpointsRejectMissingCredentialAndInvalidPath(t *testing.T) {
	h := &Authentication{}
	for _, tc := range []struct {
		name  string
		serve http.HandlerFunc
	}{
		{"verify", h.VerifyOTP}, {"resend", h.ResendOTP}, {"status", h.ActivationStatus}, {"complete", h.Complete},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, id := range []string{"invalid", "721b5492-98d1-4d85-bd96-8c7e813c9082"} {
				r := httptest.NewRequest("POST", "/", nil)
				r.SetPathValue("activationId", id)
				w := httptest.NewRecorder()
				tc.serve(w, r)
				want := 401
				if id == "invalid" {
					want = 422
				}
				if w.Code != want {
					t.Fatalf("HTTP %d want %d", w.Code, want)
				}
			}
		})
	}
	for _, fn := range []http.HandlerFunc{h.VerifyOTP, h.Complete} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(`{`))
		r.SetPathValue("activationId", "721b5492-98d1-4d85-bd96-8c7e813c9082")
		r.Header.Set("Authorization", "Activation synthetic")
		w := httptest.NewRecorder()
		fn(w, r)
		if w.Code != 400 {
			t.Fatal("malformed body accepted")
		}
	}
}

func TestSessionAndActivationEndpointsPropagateServiceFailureSafely(t *testing.T) {
	failure := errors.New("synthetic internal database detail")
	device := deviceEndpointStub{err: failure}
	h := &Authentication{LogoutService: logoutEndpointStub{err: failure}, DeviceReader: device, DevicesService: device, StatusService: statusEndpointStub{err: failure}, OTPIssuer: &issueEndpointStub{err: failure}}
	for _, fn := range []http.HandlerFunc{h.Logout, h.Devices, h.DeviceStatus, h.LogoutDevice, h.LogoutOthers} {
		r := httptest.NewRequest("POST", "/", nil)
		r.Header.Set("Authorization", "Bearer synthetic")
		w := httptest.NewRecorder()
		fn(w, r)
		if w.Code != 503 || strings.Contains(w.Body.String(), failure.Error()) {
			t.Fatal("service failure hidden or leaked")
		}
	}
	for _, fn := range []http.HandlerFunc{h.ActivationStatus, h.SubmitEmail} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(`{"email":"s@example.test","temporaryPassword":"synthetic"}`))
		r.SetPathValue("activationId", "721b5492-98d1-4d85-bd96-8c7e813c9082")
		r.Header.Set("Authorization", "Activation synthetic")
		w := httptest.NewRecorder()
		fn(w, r)
		if w.Code != 503 || strings.Contains(w.Body.String(), failure.Error()) {
			t.Fatal("service failure hidden or leaked")
		}
	}
}

func TestRefreshEndpointBodyContract(t *testing.T) {
	h := &Authentication{RefreshService: refreshHandlerStub{}}
	for _, tc := range []struct {
		body   string
		status int
	}{{`{`, 400}, {`{}`, 422}, {`{"refreshToken":"synthetic"}`, 200}} {
		w := httptest.NewRecorder()
		h.Refresh(w, httptest.NewRequest("POST", "/", strings.NewReader(tc.body)))
		if w.Code != tc.status {
			t.Fatalf("HTTP %d want %d", w.Code, tc.status)
		}
	}
}

func TestAuthenticationDependenciesAndDuplicateAuthorization(t *testing.T) {
	var absent *Authentication
	if absent.ValidateDependencies() == nil || (&Authentication{}).ValidateDependencies() == nil {
		t.Fatal("missing dependencies accepted")
	}
	h := &Authentication{StartService: &startHandlerStub{}, OTPIssuer: &issueEndpointStub{}, OTPVerifier: &verifyHandlerStub{}, StatusService: statusEndpointStub{}, CompleteService: &completeEndpointStub{}, LoginService: loginEndpointStub{}, RefreshService: refreshHandlerStub{}, ValidateService: validateEndpointStub{}, LogoutService: logoutEndpointStub{}, DevicesService: deviceEndpointStub{}, DeviceReader: deviceEndpointStub{}, Audit: &auditStub{}}
	if err := h.ValidateDependencies(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Add("Authorization", "Bearer first")
	r.Header.Add("Authorization", "Bearer second")
	if _, ok := authToken(r, "Bearer"); ok {
		t.Fatal("ambiguous credential accepted")
	}
}
