package service

import "errors"

var (
	ErrInactiveMember       = errors.New("member is inactive")
	ErrUnknownMemberStatus  = errors.New("member status is not recognized")
	ErrMemberNotFound       = errors.New("member was not found")
	ErrSavingsTransactions  = errors.New("savings transactions were not found")
	ErrInvalidMutationInput = errors.New("invalid savings mutation input")
)

const (
	MemberStatusActive   int16 = 1
	MemberStatusInactive int16 = 2
)

// ValidateMemberStatus allows only members with the confirmed active status.
func ValidateMemberStatus(status int16) error {
	switch status {
	case MemberStatusActive:
		return nil
	case MemberStatusInactive:
		return ErrInactiveMember
	default:
		return ErrUnknownMemberStatus
	}
}
