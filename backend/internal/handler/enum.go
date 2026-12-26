package handler

import "errors"

var ErrInvalidEnumParameter = errors.New("enum parameter is invalid")

// ValidateEnumParameter checks an explicitly supplied value against the
// endpoint's approved, case-sensitive enum values. Optional-field defaults
// remain the responsibility of the endpoint contract.
func ValidateEnumParameter(value string, allowed ...string) error {
	if value == "" || len(allowed) == 0 {
		return ErrInvalidEnumParameter
	}
	for _, candidate := range allowed {
		if value == candidate {
			return nil
		}
	}
	return ErrInvalidEnumParameter
}
