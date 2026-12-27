package config

import "testing"

func TestLoadPasswordResetLinkBaseURL(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{name: "https", value: "https://app.example.invalid/reset", valid: true},
		{name: "application scheme", value: "kfcis://password-reset", valid: true},
		{name: "local http", value: "http://127.0.0.1:8080/reset", valid: true},
		{name: "public http", value: "http://app.example.invalid/reset"},
		{name: "fragment", value: "https://app.example.invalid/reset#token=bad"},
		{name: "credentials", value: "https://user:secret@app.example.invalid/reset"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("AUTH_PASSWORD_RESET_LINK_BASE_URL", test.value)
			got, err := LoadPasswordResetLinkBaseURL()
			if test.valid && err != nil {
				t.Fatalf("LoadPasswordResetLinkBaseURL() error = %v", err)
			}
			if !test.valid && err == nil {
				t.Fatalf("LoadPasswordResetLinkBaseURL() accepted %q", test.value)
			}
			if test.valid && got != test.value {
				t.Fatalf("LoadPasswordResetLinkBaseURL() = %q, want %q", got, test.value)
			}
		})
	}
}
