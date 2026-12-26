package domain

import "time"

// ActivationIssueState is read under the activation transaction lock.
type ActivationIssueState struct {
	Status                string
	Email                 string
	PasswordHash          string
	PasswordPepperVersion uint16
	DuplicateEmail        bool
	LastSentAt            *time.Time
	ResendCount           int
	ResendLockedUntil     *time.Time
}

// ActivationIssue records only the digest of a successfully sent OTP.
type ActivationIssue struct {
	ID                string
	Hash              [32]byte
	KeyVersion        uint16
	SentAt            time.Time
	ResendCount       int
	ResendLockedUntil *time.Time
}
