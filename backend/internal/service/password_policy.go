package service

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

var ErrPasswordPolicy = errors.New("password does not meet the approved policy")
var ErrPasswordConfirmation = errors.New("password confirmation does not match")

// ValidatePersonalPassword accepts at least eight letters or digits.
func ValidatePersonalPassword(password, confirmation string) error {
	if password != confirmation {
		return ErrPasswordConfirmation
	}
	if !utf8.ValidString(password) || utf8.RuneCountInString(password) < 8 {
		return ErrPasswordPolicy
	}
	for _, character := range password {
		if !unicode.IsLetter(character) && !unicode.IsDigit(character) {
			return ErrPasswordPolicy
		}
	}
	return nil
}
