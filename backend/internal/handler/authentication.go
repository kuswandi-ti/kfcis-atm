package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

type activationStart interface {
	Start(context.Context, string, string, time.Time) (service.ActivationStartResult, error)
}
type otpIssue interface {
	Issue(context.Context, string, string, string, string, bool) error
}
type otpVerify interface {
	Verify(context.Context, string, string, string, time.Time) error
}
type activationStatus interface {
	Status(context.Context, string, string, time.Time) (string, error)
}
type activationComplete interface {
	Complete(context.Context, string, string, string, string, time.Time) error
}
type loginService interface {
	Login(context.Context, string, string, domain.LoginDevice, time.Time) (service.IssuedSessionTokens, error)
}
type refreshService interface {
	Refresh(context.Context, string, time.Time) (service.IssuedSessionTokens, error)
}
type validateService interface {
	Validate(context.Context, string, time.Time) (domain.CurrentSession, error)
}
type logoutService interface {
	Logout(context.Context, string, time.Time) error
}
type devicesService interface {
	LogoutDevice(context.Context, string, string, time.Time) error
	LogoutOthers(context.Context, string, time.Time) error
}
type deviceReadService interface {
	List(context.Context, string, time.Time) ([]domain.ActiveDevice, error)
	Status(context.Context, string, string, time.Time) (bool, error)
}

// Authentication contains endpoint services; construction requires all dependencies.
type Authentication struct {
	StartService    activationStart
	OTPIssuer       otpIssue
	OTPVerifier     otpVerify
	StatusService   activationStatus
	CompleteService activationComplete
	LoginService    loginService
	RefreshService  refreshService
	ValidateService validateService
	LogoutService   logoutService
	DevicesService  devicesService
	DeviceReader    deviceReadService
	Audit           rateLimitAudit
}

func (h *Authentication) ValidateDependencies() error {
	if h == nil || h.StartService == nil || h.OTPIssuer == nil || h.OTPVerifier == nil || h.StatusService == nil || h.CompleteService == nil || h.LoginService == nil || h.RefreshService == nil || h.ValidateService == nil || h.LogoutService == nil || h.DevicesService == nil || h.DeviceReader == nil || h.Audit == nil {
		return errors.New("authentication handlers require all dependencies")
	}
	return nil
}

func authToken(r *http.Request, scheme string) (string, bool) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return "", false
	}
	parts := strings.Fields(values[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], scheme) || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}
func activationID(r *http.Request) (string, bool) {
	id, err := uuid.Parse(r.PathValue("activationId"))
	if err != nil || id.Version() != 4 || id.Variant() != uuid.RFC4122 {
		return "", false
	}
	return id.String(), true
}
func validationError(w http.ResponseWriter) {
	status, value := NewValidationError("")
	_ = WriteError(w, status, value)
}
func requestError(w http.ResponseWriter) {
	status, value := NewInvalidRequestError("")
	_ = WriteError(w, status, value)
}

func (h *Authentication) writeFailure(w http.ResponseWriter, r *http.Request, err error) {
	retryable := false
	var status int
	var value APIError
	switch {
	case errors.Is(err, domain.ErrActivationNotPrepared):
		status = http.StatusUnprocessableEntity
		value = APIError{Code: "VALIDATION_ERROR", Message: "Akun Anda belum terdaftar untuk aktivasi Mobile App. Silakan hubungi pengurus koperasi.", Retryable: &retryable}
	case errors.Is(err, domain.ErrInvalidCredentials), errors.Is(err, domain.ErrActivationPasswordInvalid):
		status = http.StatusUnauthorized
		value = APIError{Code: "INVALID_CREDENTIALS", Message: "Identitas atau kata sandi tidak valid.", Retryable: &retryable}
	case errors.Is(err, domain.ErrAccountLocked):
		status = http.StatusForbidden
		value = APIError{Code: "ACCESS_DENIED", Message: "Akun Anda terkunci sementara. Silakan coba kembali setelah masa kunci berakhir.", Retryable: &retryable}
	case errors.Is(err, domain.ErrSessionInvalid), errors.Is(err, domain.ErrActivationCredentialInvalid):
		status = http.StatusUnauthorized
		value = APIError{Code: "SESSION_INVALID", Message: "Sesi tidak valid. Silakan mulai kembali.", Retryable: &retryable}
	case errors.Is(err, domain.ErrMemberInactive):
		status = http.StatusForbidden
		value = APIError{Code: "MEMBER_INACTIVE", Message: "Keanggotaan Anda tidak aktif.", Retryable: &retryable}
	case errors.Is(err, domain.ErrDeviceLimit):
		status = http.StatusConflict
		value = APIError{Code: "DEVICE_LIMIT_EXCEEDED", Message: "Batas perangkat aktif telah tercapai. Keluar dari salah satu perangkat terlebih dahulu.", Retryable: &retryable}
	case errors.Is(err, domain.ErrActivationEmailMismatch):
		status = http.StatusUnprocessableEntity
		value = APIError{Code: "VALIDATION_ERROR", Message: "Email yang Anda masukkan tidak cocok dengan NIK Anggota. Silakan periksa kembali atau hubungi pengurus koperasi.", Retryable: &retryable}
	case errors.Is(err, domain.ErrActivationEmailDuplicate):
		status = http.StatusUnprocessableEntity
		value = APIError{Code: "VALIDATION_ERROR", Message: "Email tidak dapat digunakan untuk aktivasi akun karena sudah digunakan anggota lain. Silakan hubungi pengurus koperasi.", Retryable: &retryable}
	case errors.Is(err, domain.ErrDeviceNotFound):
		status = http.StatusNotFound
		value = APIError{Code: "RESOURCE_NOT_FOUND", Message: "Data yang diminta tidak ditemukan.", Retryable: &retryable}
	case errors.Is(err, service.ErrLoginServiceClosed):
		status, value = NewServiceClosedError("")
	case errors.Is(err, service.ErrServiceHoursUnknown), errors.Is(err, service.ErrInvalidServiceHours):
		status, value = NewServiceUnavailableError("")
	case errors.Is(err, service.ErrOTPResendLimited):
		if h.Audit.RecordRateLimitRejection(r.Context()) != nil {
			status, value = NewServiceUnavailableError("")
			break
		}
		retryable = true
		status = http.StatusTooManyRequests
		value = APIError{Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak permintaan. Silakan coba kembali nanti.", Retryable: &retryable}
	case errors.Is(err, domain.ErrAccountNotActivated):
		status = http.StatusUnprocessableEntity
		value = APIError{Code: "VALIDATION_ERROR", Message: "Akun belum diaktivasi atau email belum diverifikasi.", Retryable: &retryable}
	case errors.Is(err, service.ErrActivationIssueRejected), errors.Is(err, service.ErrOTPInvalid), errors.Is(err, service.ErrActivationPasswordInvalid), errors.Is(err, service.ErrLoginInputInvalid), errors.Is(err, domain.ErrActivationPrerequisite), errors.Is(err, domain.ErrAlreadyActivated), errors.Is(err, domain.ErrCannotRevokeCurrent):
		status, value = NewValidationError("")
	default:
		status, value = NewServiceUnavailableError("")
	}
	_ = WriteError(w, status, value)
}

func (h *Authentication) Start(w http.ResponseWriter, r *http.Request) {
	var body struct {
		NIK               string `json:"nik"`
		TemporaryPassword string `json:"temporaryPassword"`
	}
	if DecodeJSON(r, &body) != nil {
		requestError(w)
		return
	}
	if body.NIK == "" || body.TemporaryPassword == "" {
		validationError(w)
		return
	}
	result, err := h.StartService.Start(r.Context(), body.NIK, body.TemporaryPassword, time.Now())
	if err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, result, nil)
}
func (h *Authentication) SubmitEmail(w http.ResponseWriter, r *http.Request) {
	id, ok := activationID(r)
	if !ok {
		validationError(w)
		return
	}
	token, ok := authToken(r, "Activation")
	if !ok {
		h.writeFailure(w, r, domain.ErrActivationCredentialInvalid)
		return
	}
	var body struct {
		Email             string `json:"email"`
		TemporaryPassword string `json:"temporaryPassword"`
	}
	if DecodeJSON(r, &body) != nil {
		requestError(w)
		return
	}
	if body.Email == "" || body.TemporaryPassword == "" {
		validationError(w)
		return
	}
	if err := h.OTPIssuer.Issue(r.Context(), id, token, body.Email, body.TemporaryPassword, false); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}
func (h *Authentication) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	id, ok := activationID(r)
	if !ok {
		validationError(w)
		return
	}
	token, ok := authToken(r, "Activation")
	if !ok {
		h.writeFailure(w, r, domain.ErrActivationCredentialInvalid)
		return
	}
	var body struct {
		OTP string `json:"otp"`
	}
	if DecodeJSON(r, &body) != nil {
		requestError(w)
		return
	}
	if err := h.OTPVerifier.Verify(r.Context(), id, token, body.OTP, time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}
func (h *Authentication) ResendOTP(w http.ResponseWriter, r *http.Request) {
	id, ok := activationID(r)
	if !ok {
		validationError(w)
		return
	}
	token, ok := authToken(r, "Activation")
	if !ok {
		h.writeFailure(w, r, domain.ErrActivationCredentialInvalid)
		return
	}
	if err := h.OTPIssuer.Issue(r.Context(), id, token, "", "", true); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}
func (h *Authentication) ActivationStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := activationID(r)
	if !ok {
		validationError(w)
		return
	}
	token, ok := authToken(r, "Activation")
	if !ok {
		h.writeFailure(w, r, domain.ErrActivationCredentialInvalid)
		return
	}
	status, err := h.StatusService.Status(r.Context(), id, token, time.Now())
	if err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, map[string]string{"status": status}, nil)
}
func (h *Authentication) Complete(w http.ResponseWriter, r *http.Request) {
	id, ok := activationID(r)
	if !ok {
		validationError(w)
		return
	}
	token, ok := authToken(r, "Activation")
	if !ok {
		h.writeFailure(w, r, domain.ErrActivationCredentialInvalid)
		return
	}
	var body struct {
		Password     string `json:"newPassword"`
		Confirmation string `json:"confirmPassword"`
	}
	if DecodeJSON(r, &body) != nil {
		requestError(w)
		return
	}
	if err := h.CompleteService.Complete(r.Context(), id, token, body.Password, body.Confirmation, time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}

func (h *Authentication) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Identity string `json:"identity"`
		Password string `json:"password"`
		Device   struct {
			Identifier      string  `json:"deviceIdentifier"`
			Name            string  `json:"deviceName"`
			Type            string  `json:"deviceType"`
			OperatingSystem string  `json:"operatingSystem"`
			AppVersion      *string `json:"appVersion"`
		} `json:"device"`
	}
	if DecodeJSON(r, &body) != nil {
		requestError(w)
		return
	}
	device := domain.LoginDevice{Identifier: body.Device.Identifier, Name: body.Device.Name, Type: body.Device.Type, OperatingSystem: body.Device.OperatingSystem, AppVersion: body.Device.AppVersion}
	tokens, err := h.LoginService.Login(r.Context(), body.Identity, body.Password, device, time.Now())
	if err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, tokens, nil)
}
func (h *Authentication) Refresh(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"refreshToken"`
	}
	if DecodeJSON(r, &body) != nil {
		requestError(w)
		return
	}
	if body.Token == "" {
		validationError(w)
		return
	}
	result, err := h.RefreshService.Refresh(r.Context(), body.Token, time.Now())
	if err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, result, nil)
}
func (h *Authentication) ValidateSession(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "Bearer")
	if !ok {
		h.writeFailure(w, r, domain.ErrSessionInvalid)
		return
	}
	session, err := h.ValidateService.Validate(r.Context(), token, time.Now())
	if err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, struct {
		Valid     bool      `json:"valid"`
		ExpiresAt time.Time `json:"accessTokenExpiresAt"`
	}{true, session.AccessExpiresAt}, nil)
}
func (h *Authentication) Logout(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "Bearer")
	if !ok {
		h.writeFailure(w, r, domain.ErrSessionInvalid)
		return
	}
	if err := h.LogoutService.Logout(r.Context(), token, time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}
func (h *Authentication) Devices(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "Bearer")
	if !ok {
		h.writeFailure(w, r, domain.ErrSessionInvalid)
		return
	}
	devices, err := h.DeviceReader.List(r.Context(), token, time.Now())
	if err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, struct {
		Devices []domain.ActiveDevice `json:"devices"`
	}{devices}, nil)
}
func (h *Authentication) DeviceStatus(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "Bearer")
	if !ok {
		h.writeFailure(w, r, domain.ErrSessionInvalid)
		return
	}
	id := r.PathValue("deviceId")
	active, err := h.DeviceReader.Status(r.Context(), token, id, time.Now())
	if err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, struct {
		ID     string `json:"deviceId"`
		Active bool   `json:"active"`
	}{strings.ToLower(id), active}, nil)
}
func (h *Authentication) LogoutDevice(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "Bearer")
	if !ok {
		h.writeFailure(w, r, domain.ErrSessionInvalid)
		return
	}
	if err := h.DevicesService.LogoutDevice(r.Context(), token, r.PathValue("deviceId"), time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}
func (h *Authentication) LogoutOthers(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "Bearer")
	if !ok {
		h.writeFailure(w, r, domain.ErrSessionInvalid)
		return
	}
	if err := h.DevicesService.LogoutOthers(r.Context(), token, time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}
