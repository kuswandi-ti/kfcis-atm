package handler

import (
	"errors"
	"testing"
)

func TestValidateEnumParameter(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		allowed []string
		wantErr bool
	}{
		{name: "service code login", value: "login", allowed: []string{"login", "member-data"}},
		{name: "service code member data", value: "member-data", allowed: []string{"login", "member-data"}},
		{name: "loan filter exact value", value: "PaidOff", allowed: []string{"All", "Active", "PaidOff"}},
		{name: "case sensitive", value: "active", allowed: []string{"All", "Active", "PaidOff"}, wantErr: true},
		{name: "unknown value", value: "Pending", allowed: []string{"All", "Active", "PaidOff"}, wantErr: true},
		{name: "empty value", value: "", allowed: []string{"login", "member-data"}, wantErr: true},
		{name: "no approved values", value: "login", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateEnumParameter(test.value, test.allowed...)
			if test.wantErr {
				if !errors.Is(err, ErrInvalidEnumParameter) {
					t.Fatalf("ValidateEnumParameter() error = %v, want %v", err, ErrInvalidEnumParameter)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateEnumParameter() error = %v", err)
			}
		})
	}
}
