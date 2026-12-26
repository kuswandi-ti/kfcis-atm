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
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

type loginEndpointStub struct{ err error }

func (s loginEndpointStub) Login(_ context.Context, _, _ string, _ domain.LoginDevice, _ time.Time) (service.IssuedSessionTokens, error) {
	return service.IssuedSessionTokens{AccessToken: "synthetic-access", RefreshToken: "synthetic-refresh"}, s.err
}

type validateEndpointStub struct{ err error }

func (s validateEndpointStub) Validate(context.Context, string, time.Time) (domain.CurrentSession, error) {
	return domain.CurrentSession{AccessExpiresAt: time.Now().Add(time.Minute)}, s.err
}

type logoutEndpointStub struct{ err error }

func (s logoutEndpointStub) Logout(context.Context, string, time.Time) error { return s.err }

type deviceEndpointStub struct{ err error }

func (s deviceEndpointStub) List(context.Context, string, time.Time) ([]domain.ActiveDevice, error) {
	return []domain.ActiveDevice{{DeviceID: "synthetic"}}, s.err
}
func (s deviceEndpointStub) Status(context.Context, string, string, time.Time) (bool, error) {
	return true, s.err
}
func (s deviceEndpointStub) LogoutDevice(context.Context, string, string, time.Time) error {
	return s.err
}
func (s deviceEndpointStub) LogoutOthers(context.Context, string, time.Time) error { return s.err }

func TestSessionEndpointsAuthenticationAndFailureHandling(t *testing.T) {
	validLogin := `{"identity":"synthetic","password":"synthetic","device":{"deviceIdentifier":"test","deviceName":"test","deviceType":"test","operatingSystem":"test"}}`
	login := &Authentication{LoginService: loginEndpointStub{}}
	w := httptest.NewRecorder()
	login.Login(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(validLogin)))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "synthetic-access") {
		t.Fatal("login response missing tokens")
	}
	w = httptest.NewRecorder()
	login.Login(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{`)))
	if w.Code != 400 {
		t.Fatal("malformed login accepted")
	}
	login.LoginService = loginEndpointStub{err: domain.ErrMemberInactive}
	w = httptest.NewRecorder()
	login.Login(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(validLogin)))
	if w.Code != 403 {
		t.Fatal("inactive login accepted")
	}
	device := deviceEndpointStub{}
	h := &Authentication{ValidateService: validateEndpointStub{}, LogoutService: logoutEndpointStub{}, DeviceReader: device, DevicesService: device}
	for _, tc := range []struct {
		name     string
		handler  http.HandlerFunc
		contains string
	}{
		{"validate", h.ValidateSession, `"valid":true`}, {"logout", h.Logout, `"data":null`}, {"devices", h.Devices, `"devices"`}, {"device status", h.DeviceStatus, `"active":true`}, {"logout device", h.LogoutDevice, `"data":null`}, {"logout others", h.LogoutOthers, `"data":null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.SetPathValue("deviceId", "synthetic")
			w := httptest.NewRecorder()
			tc.handler(w, r)
			if w.Code != 401 {
				t.Fatal("missing bearer token accepted")
			}
			r = httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("Authorization", "Bearer synthetic-token")
			r.SetPathValue("deviceId", "synthetic")
			w = httptest.NewRecorder()
			tc.handler(w, r)
			if w.Code != 200 || !strings.Contains(w.Body.String(), tc.contains) {
				t.Fatalf("unexpected status=%d", w.Code)
			}
		})
	}
	h.ValidateService = validateEndpointStub{err: errors.New("internal synthetic error")}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer synthetic-token")
	w = httptest.NewRecorder()
	h.ValidateSession(w, r)
	if w.Code != 503 || strings.Contains(w.Body.String(), "internal synthetic error") {
		t.Fatal("internal error leaked")
	}
}
