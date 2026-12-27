package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/handler"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/middleware"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/repository"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

// DevelopmentAuthenticationHandler composes only the approved local API.
// Its process-local rate limits must not be used for multiple instances.
func DevelopmentAuthenticationHandler(a *App, requestTimeout time.Duration, loggers ...*slog.Logger) (http.Handler, error) {
	return DevelopmentAuthenticationHandlerWithAudit(a, requestTimeout, nil, loggers...)
}

// DevelopmentAuthenticationHandlerWithAudit allows a committed-audit sink to be
// injected independently of the operational logger, without duplicate log_type.
func DevelopmentAuthenticationHandlerWithAudit(a *App, requestTimeout time.Duration, sink domain.AuthenticationAuditSink, loggers ...*slog.Logger) (http.Handler, error) {
	if a == nil || a.Environment() != "development" || a.Database() == nil || requestTimeout <= 0 {
		return nil, errors.New("single-instance development application and timeout are required")
	}
	if sink == nil {
		sink = NewAuthenticationAuditSink(os.Stderr, a.LogLevel(), a.Environment())
	}
	logger, err := selectLogger(a.Environment(), a.LogLevel(), loggers)
	if err != nil {
		return nil, err
	}
	pepper, err := config.LoadPasswordPepperConfig()
	if err != nil {
		return nil, err
	}
	otp, err := config.LoadActivationOTPConfig(pepper)
	if err != nil {
		return nil, err
	}
	mail, err := config.LoadResendEmailConfig()
	if err != nil {
		return nil, err
	}
	passwords, err := security.NewPasswordHasher(pepper.ActiveVersion, pepper.Keys)
	if err != nil {
		return nil, err
	}
	temporarySecret, err := config.LoadActivationTemporaryPassword()
	if err != nil {
		return nil, err
	}
	temporaryPasswords, err := security.NewTemporaryPasswordVerifier(temporarySecret)
	if err != nil {
		return nil, err
	}
	hasher, err := security.NewActivationOTPHasher(otp.ActiveVersion, otp.Keys)
	if err != nil {
		return nil, err
	}
	sender, err := service.NewResendEmailSender(mail)
	if err != nil {
		return nil, err
	}
	activation, err := repository.NewActivationRepository(a.Database(), sink)
	if err != nil {
		return nil, err
	}
	sessions, err := repository.NewSessionRepository(a.Database(), sink)
	if err != nil {
		return nil, err
	}
	schedule, err := repository.NewServiceHoursRepository(a.Database())
	if err != nil {
		return nil, err
	}
	audit, err := repository.NewAuthenticationAudit(a.Database(), sink)
	if err != nil {
		return nil, err
	}
	hours, err := service.NewLoginServiceHours(schedule)
	if err != nil {
		return nil, err
	}
	start, err := service.NewActivationStartService(activation, temporaryPasswords)
	if err != nil {
		return nil, err
	}
	issuer, err := service.NewActivationOTPIssuer(activation, temporaryPasswords, hasher, sender)
	if err != nil {
		return nil, err
	}
	verify, err := service.NewActivationOTPVerifier(activation, hasher)
	if err != nil {
		return nil, err
	}
	status, err := service.NewActivationStatusService(activation)
	if err != nil {
		return nil, err
	}
	complete, err := service.NewActivationCompleteService(activation, passwords)
	if err != nil {
		return nil, err
	}
	login, err := service.NewSessionLoginService(sessions, passwords, hours)
	if err != nil {
		return nil, err
	}
	refresh, err := service.NewSessionRefreshService(sessions)
	if err != nil {
		return nil, err
	}
	validate, err := service.NewSessionValidateService(sessions)
	if err != nil {
		return nil, err
	}
	logout, err := service.NewSessionLogoutService(sessions)
	if err != nil {
		return nil, err
	}
	devices, err := service.NewSessionDevicesService(sessions)
	if err != nil {
		return nil, err
	}
	reader, err := service.NewSessionDeviceReader(sessions)
	if err != nil {
		return nil, err
	}
	passwordsRepo, err := repository.NewPasswordManagementRepository(a.Database(), sink)
	if err != nil {
		return nil, err
	}
	linkBase, err := config.LoadPasswordResetLinkBaseURL()
	if err != nil {
		return nil, err
	}
	passwordChanger, err := service.NewPasswordChangeService(passwordsRepo, passwords, sender, logger)
	if err != nil {
		return nil, err
	}
	passwordResetter, err := service.NewPasswordResetService(passwordsRepo, passwords, sender, linkBase, logger)
	if err != nil {
		return nil, err
	}
	passwordHandlers := &handler.PasswordManagement{Changer: passwordChanger, Resetter: passwordResetter}
	if err = passwordHandlers.ValidateDependencies(); err != nil {
		return nil, err
	}
	h := &handler.Authentication{StartService: start, OTPIssuer: issuer, OTPVerifier: verify, StatusService: status, CompleteService: complete, LoginService: login, RefreshService: refresh, ValidateService: validate, LogoutService: logout, DevicesService: devices, DeviceReader: reader, Audit: audit}
	if err = h.ValidateDependencies(); err != nil {
		return nil, err
	}
	window, err := service.NewLocalSlidingWindow(10000)
	if err != nil {
		return nil, err
	}
	peer, err := service.NewDevelopmentIPLimit(a.Environment(), 10000)
	if err != nil {
		return nil, err
	}
	global, err := service.NewDevelopmentGlobalLimit(a.Environment())
	if err != nil {
		return nil, err
	}
	refreshLimit, err := handler.SessionLimit(sessions, true)
	if err != nil {
		return nil, err
	}
	sessionLimit, err := handler.SessionLimit(sessions, false)
	if err != nil {
		return nil, err
	}
	wrap := func(fn http.HandlerFunc, selector func(*http.Request) ([]service.SlidingWindowLimit, error)) (http.Handler, error) {
		return handler.EndpointRateLimit(fn, window, audit, selector)
	}
	startHandler, err := wrap(h.Start, handler.DevelopmentStartActivationLimit)
	if err != nil {
		return nil, err
	}
	emailHandler, err := wrap(h.SubmitEmail, handler.ActivationEmailLimit)
	if err != nil {
		return nil, err
	}
	refreshHandler, err := wrap(h.Refresh, refreshLimit)
	if err != nil {
		return nil, err
	}
	operations := map[Operation]http.Handler{
		OperationStartActivation: startHandler, OperationSubmitActivationEmail: emailHandler,
		OperationVerifyActivationOTP: http.HandlerFunc(h.VerifyOTP), OperationResendActivationOTP: http.HandlerFunc(h.ResendOTP), OperationGetActivationStatus: http.HandlerFunc(h.ActivationStatus), OperationCompleteActivation: http.HandlerFunc(h.Complete), OperationLogin: http.HandlerFunc(h.Login), OperationRefreshToken: refreshHandler,
	}
	for operation, fn := range map[Operation]http.HandlerFunc{OperationLogoutCurrentSession: h.Logout, OperationValidateCurrentSession: h.ValidateSession, OperationGetActiveDevices: h.Devices, OperationLogoutDevice: h.LogoutDevice, OperationLogoutOtherDevices: h.LogoutOthers, OperationGetDeviceSessionStatus: h.DeviceStatus} {
		wrapped, err := wrap(fn, sessionLimit)
		if err != nil {
			return nil, err
		}
		operations[operation] = wrapped
	}
	changeHandler, err := wrap(passwordHandlers.Change, sessionLimit)
	if err != nil {
		return nil, err
	}
	requestResetHandler, err := wrap(passwordHandlers.RequestReset, handler.PasswordResetRequestLimit)
	if err != nil {
		return nil, err
	}
	validateResetHandler, err := wrap(passwordHandlers.ValidateResetToken, handler.PasswordResetTokenLimit)
	if err != nil {
		return nil, err
	}
	completeResetHandler, err := wrap(passwordHandlers.CompleteReset, handler.PasswordResetCompleteLimit)
	if err != nil {
		return nil, err
	}
	resetStatusHandler, err := wrap(passwordHandlers.ResetStatus, handler.PasswordResetTokenLimit)
	if err != nil {
		return nil, err
	}
	operations[OperationChangePassword] = changeHandler
	operations[OperationRequestPasswordReset] = requestResetHandler
	operations[OperationValidatePasswordReset] = validateResetHandler
	operations[OperationCompletePasswordReset] = completeResetHandler
	operations[OperationGetPasswordResetStatus] = resetStatusHandler
	if err := protectDevelopmentBearerOperations(operations, validate); err != nil {
		return nil, err
	}
	mux, err := NewAuthenticationRouter(operations)
	if err != nil {
		return nil, err
	}
	limited, err := handler.DevelopmentPeerRateLimit(mux, peer, audit)
	if err != nil {
		return nil, err
	}
	limited, err = handler.GlobalRateLimit(limited, global, audit)
	if err != nil {
		return nil, err
	}
	limited, err = withDevelopmentHealth(a, requestTimeout, limited)
	if err != nil {
		return nil, err
	}
	limited = middleware.Recovery(limited, logger)
	limited = middleware.AccessLogging(limited, logger)
	limited = handler.RequestID(limited)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		limited.ServeHTTP(w, r.WithContext(ctx))
	}), nil
}
