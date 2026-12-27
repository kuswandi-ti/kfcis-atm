package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// AuthenticationAuditEvent contains only the metadata approved for the JSON
// mirror. Member, device, session, credential and request-body fields are absent.
type AuthenticationAuditEvent struct {
	ID              int64
	OccurredAt      time.Time
	Type            string
	Outcome         string
	FailureCategory string
	RequestID       string
}

// AuthenticationAuditSink receives only committed, validated SQL audit metadata.
type AuthenticationAuditSink func(context.Context, AuthenticationAuditEvent)

// ValidAuthenticationAuditMetadata limits mirror data to server-owned enums.
func ValidAuthenticationAuditMetadata(event AuthenticationAuditEvent) bool {
	return event.ID > 0 && !event.OccurredAt.IsZero() && ValidAuthenticationAuditLabels(event)
}

// ValidAuthenticationAuditLabels validates labels before the database assigns
// the event ID and UTC timestamp.
func ValidAuthenticationAuditLabels(event AuthenticationAuditEvent) bool {
	if event.Outcome != "Success" && event.Outcome != "Failed" {
		return false
	}
	switch event.Type {
	case "RateLimitRejected", "ActivationStart", "ActivationCompleted", "OTPIssued", "OTPResent", "OTPVerify", "OTPExpired", "OTPLocked",
		"Login", "Logout", "MemberInactive", "LogoutDevice", "LogoutOtherDevices", "RefreshReuse", "RefreshRotated",
		"PasswordResetRequested", "PasswordResetEmailAccepted", "PasswordResetEmailFailed", "PasswordResetCompleted",
		"PasswordChanged", "PasswordChangeEmailFailed", "SessionCreated", "SessionExpired", "SessionRevoked", "SessionRejected", "DeviceRegistered":
	default:
		return false
	}
	if !ValidAuthenticationAuditCategory(event.FailureCategory) {
		return false
	}
	if event.RequestID != "" {
		id, err := uuid.Parse(event.RequestID)
		if err != nil || id.Version() != 4 || id.Variant() != uuid.RFC4122 || id.String() != event.RequestID {
			return false
		}
	}
	return true
}

// ValidAuthenticationAuditCategory never accepts arbitrary error text as a label.
func ValidAuthenticationAuditCategory(category string) bool {
	switch category {
	case "", "Credentials", "Locked", "Inactive", "NotActivated", "DeviceLimit", "TokenReuse", "EmailDelivery", "Active",
		"Expired", "Revoked", "RateLimit", "Validation", "InvalidCredential", "NotPrepared", "EmailMismatch", "DuplicateEmail",
		"Prerequisite", "AlreadyActivated", "Technical":
		return true
	default:
		return false
	}
}

// AuthenticationAuditFailure preserves the original service error while adding
// a server-selected category for repository audit persistence.
type AuthenticationAuditFailure struct {
	Cause    error
	Category string
}

func (e *AuthenticationAuditFailure) Error() string { return "authentication decision failed" }
func (e *AuthenticationAuditFailure) Unwrap() error { return e.Cause }
