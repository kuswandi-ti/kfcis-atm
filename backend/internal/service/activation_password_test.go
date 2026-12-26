package service

import (
	"strings"
	"testing"
)

func TestValidateActivationPassword(t *testing.T) {
	for _, tc := range []struct {
		password, confirmation string
		valid                  bool
	}{
		{"abcdefgh", "abcdefgh", true},
		{"12345678", "12345678", true},
		{"AbC12345", "AbC12345", true},
		{strings.Repeat("a", 1024), strings.Repeat("a", 1024), true},
		{"abcdefg", "abcdefg", false},
		{"abcdefgh", "abcdefgH", false},
		{"abcde 12", "abcde 12", false},
		{"abcdef!1", "abcdef!1", false},
		{"abcdefé1", "abcdefé1", false},
	} {
		if got := ValidateActivationPassword(tc.password, tc.confirmation) == nil; got != tc.valid {
			t.Errorf("unexpected validation result for case with length %d", len(tc.password))
		}
	}
}
