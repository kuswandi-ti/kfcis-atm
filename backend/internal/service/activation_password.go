package service

import "errors"

var ErrActivationPasswordInvalid = errors.New("activation password does not meet the approved policy")

// ValidateActivationPassword applies the Owner-approved activation policy.
func ValidateActivationPassword(password, confirmation string) error {
	if len(password) < 8 || password != confirmation {
		return ErrActivationPasswordInvalid
	}
	for i := 0; i < len(password); i++ {
		c := password[i]
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return ErrActivationPasswordInvalid
		}
	}
	return nil
}
