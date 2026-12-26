package domain

import "time"

// ActivationOTPState is read while the activation and OTP rows are locked.
type ActivationOTPState struct {
	Hash           [32]byte
	KeyVersion     uint16
	ExpiresAt      time.Time
	FailedAttempts int
}

// ActivationOTPDecision describes the state transition made under the lock.
type ActivationOTPDecision struct {
	Status         string
	FailedAttempts int
	VerifiedAt     *time.Time
	TerminalAt     *time.Time
}
