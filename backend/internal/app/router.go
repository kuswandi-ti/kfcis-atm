package app

import (
	"fmt"
	"net/http"
)

// Operation identifies a logical API operation in the versioned HTTP contract.
type Operation string

const (
	OperationStartActivation          Operation = "startActivation"
	OperationSubmitActivationEmail    Operation = "submitActivationEmail"
	OperationVerifyActivationOTP      Operation = "verifyActivationOtp"
	OperationResendActivationOTP      Operation = "resendActivationOtp"
	OperationGetActivationStatus      Operation = "getActivationStatus"
	OperationCompleteActivation       Operation = "completeActivation"
	OperationLogin                    Operation = "login"
	OperationRefreshToken             Operation = "refreshToken"
	OperationLogoutCurrentSession     Operation = "logoutCurrentSession"
	OperationValidateCurrentSession   Operation = "validateCurrentSession"
	OperationRequestPasswordReset     Operation = "requestPasswordReset"
	OperationValidatePasswordReset    Operation = "validatePasswordResetToken"
	OperationCompletePasswordReset    Operation = "completePasswordReset"
	OperationGetPasswordResetStatus   Operation = "getPasswordResetStatus"
	OperationGetAccountInformation    Operation = "getAccountInformation"
	OperationChangePassword           Operation = "changePassword"
	OperationGetActiveDevices         Operation = "getActiveDevices"
	OperationLogoutDevice             Operation = "logoutDevice"
	OperationLogoutOtherDevices       Operation = "logoutOtherDevices"
	OperationGetDeviceSessionStatus   Operation = "getDeviceSessionStatus"
	OperationGetDashboardSummary      Operation = "getDashboardSummary"
	OperationGetSavingsSummary        Operation = "getSavingsSummary"
	OperationGetSavingsMutations      Operation = "getSavingsMutations"
	OperationGetLoans                 Operation = "getLoans"
	OperationGetLoanDetails           Operation = "getLoanDetails"
	OperationGetLoanInstallments      Operation = "getLoanInstallments"
	OperationGetServiceStatusAndHours Operation = "getServiceStatusAndHours"
	OperationGetServiceAvailability   Operation = "getServiceAvailability"
)

type route struct {
	operation Operation
	pattern   string
}

var apiRoutes = []route{
	{OperationStartActivation, "POST /api/v1/activations"},
	{OperationSubmitActivationEmail, "POST /api/v1/activations/{activationId}/email"},
	{OperationVerifyActivationOTP, "POST /api/v1/activations/{activationId}/otp/verify"},
	{OperationResendActivationOTP, "POST /api/v1/activations/{activationId}/otp/resend"},
	{OperationGetActivationStatus, "GET /api/v1/activations/{activationId}"},
	{OperationCompleteActivation, "POST /api/v1/activations/{activationId}/complete"},
	{OperationLogin, "POST /api/v1/sessions"},
	{OperationRefreshToken, "POST /api/v1/sessions/refresh"},
	{OperationLogoutCurrentSession, "DELETE /api/v1/sessions/current"},
	{OperationValidateCurrentSession, "GET /api/v1/sessions/current"},
	{OperationRequestPasswordReset, "POST /api/v1/password-resets"},
	{OperationValidatePasswordReset, "POST /api/v1/password-resets/validate-token"},
	{OperationCompletePasswordReset, "POST /api/v1/password-resets/complete"},
	{OperationGetPasswordResetStatus, "GET /api/v1/password-resets/{resetRequestId}"},
	{OperationGetAccountInformation, "GET /api/v1/account"},
	{OperationChangePassword, "POST /api/v1/account/password"},
	{OperationGetActiveDevices, "GET /api/v1/account/devices"},
	{OperationLogoutDevice, "DELETE /api/v1/account/devices/{deviceId}/session"},
	{OperationLogoutOtherDevices, "POST /api/v1/account/sessions/logout-others"},
	{OperationGetDeviceSessionStatus, "GET /api/v1/account/devices/{deviceId}/session-status"},
	{OperationGetDashboardSummary, "GET /api/v1/dashboard/summary"},
	{OperationGetSavingsSummary, "GET /api/v1/savings/summary"},
	{OperationGetSavingsMutations, "GET /api/v1/savings/mutations"},
	{OperationGetLoans, "GET /api/v1/loans"},
	{OperationGetLoanDetails, "GET /api/v1/loans/{loanId}"},
	{OperationGetLoanInstallments, "GET /api/v1/loans/{loanId}/installments"},
	{OperationGetServiceStatusAndHours, "GET /api/v1/service-hours"},
	{OperationGetServiceAvailability, "GET /api/v1/service-hours/availability"},
}

var authenticationOperations = []Operation{
	OperationStartActivation,
	OperationSubmitActivationEmail,
	OperationVerifyActivationOTP,
	OperationResendActivationOTP,
	OperationGetActivationStatus,
	OperationCompleteActivation,
	OperationLogin,
	OperationRefreshToken,
	OperationLogoutCurrentSession,
	OperationValidateCurrentSession,
	OperationGetActiveDevices,
	OperationLogoutDevice,
	OperationLogoutOtherDevices,
	OperationGetDeviceSessionStatus,
	OperationChangePassword,
	OperationRequestPasswordReset,
	OperationValidatePasswordReset,
	OperationCompletePasswordReset,
	OperationGetPasswordResetStatus,
}

// NewRouter registers every v1 route and requires a handler from its owning
// feature module. Requiring handlers prevents silently exposing placeholder
// behavior while later feature tasks are still pending.
func NewRouter(handlers map[Operation]http.Handler) (*http.ServeMux, error) {
	return newRouter(apiRoutes, handlers)
}

// NewAuthenticationRouter registers the Development activation, session,
// device-session, and password-management operations.
func NewAuthenticationRouter(handlers map[Operation]http.Handler) (*http.ServeMux, error) {
	return newRouter(routesForOperations(authenticationOperations), handlers)
}

func routesForOperations(operations []Operation) []route {
	selected := make(map[Operation]struct{}, len(operations))
	for _, operation := range operations {
		selected[operation] = struct{}{}
	}
	routes := make([]route, 0, len(operations))
	for _, item := range apiRoutes {
		if _, ok := selected[item.operation]; ok {
			routes = append(routes, item)
		}
	}
	return routes
}

func newRouter(routes []route, handlers map[Operation]http.Handler) (*http.ServeMux, error) {
	for operation := range handlers {
		found := false
		for _, item := range routes {
			if operation == item.operation {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("register API routes: unknown operation %s", operation)
		}
	}

	mux := http.NewServeMux()
	for _, item := range routes {
		handler, ok := handlers[item.operation]
		if !ok || handler == nil {
			return nil, fmt.Errorf("register API routes: missing handler for %s", item.operation)
		}
		mux.Handle(item.pattern, handler)
	}

	return mux, nil
}
