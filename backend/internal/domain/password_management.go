package domain

import "errors"

var ErrPasswordManagementInvalid = errors.New("password management request is invalid")
var ErrPasswordResetTokenInvalid = errors.New("password reset token is invalid")
var ErrPasswordResetRateLimited = errors.New("password reset request limit reached")
var ErrPasswordCurrentInvalid = errors.New("current password is invalid")
var ErrPasswordUnchanged = errors.New("new password must differ from current password")

// PasswordResetDelivery contains one-time values used only for immediate email delivery.
type PasswordResetDelivery struct {
	RequestID string
	Email     string
}

// PasswordResetStatus is the safe state returned to a client after an uncertain completion.
type PasswordResetStatus struct {
	Status string `json:"status"`
}
