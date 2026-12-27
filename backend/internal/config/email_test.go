package config

import "testing"

func TestLoadEmailSelectsConfiguredProvider(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings settings
		provider string
	}{
		{name: "default resend", settings: settings{"RESEND_API_KEY": "key", "RESEND_FROM_EMAIL": "noreply@example.test", "RESEND_REQUEST_TIMEOUT": "1s"}, provider: "resend"},
		{name: "brevo", settings: settings{"EMAIL_PROVIDER": "brevo", "BREVO_API_KEY": "key", "BREVO_FROM_EMAIL": "noreply@example.test", "BREVO_REQUEST_TIMEOUT": "2s"}, provider: "brevo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.settings.loadEmail()
			if err != nil || got.Provider != tc.provider {
				t.Fatalf("loadEmail() = %#v, %v", got, err)
			}
		})
	}
}

func TestLoadEmailRejectsInvalidProviderOrSelectedSettings(t *testing.T) {
	for _, settings := range []settings{
		{"EMAIL_PROVIDER": "unknown"},
		{"EMAIL_PROVIDER": "brevo", "BREVO_API_KEY": "key", "BREVO_FROM_EMAIL": "invalid", "BREVO_REQUEST_TIMEOUT": "1s"},
		{"EMAIL_PROVIDER": "brevo", "BREVO_API_KEY": "key", "BREVO_FROM_EMAIL": "noreply@example.test", "BREVO_REQUEST_TIMEOUT": "0s"},
		{"EMAIL_PROVIDER": "resend"},
	} {
		if _, err := settings.loadEmail(); err == nil {
			t.Fatalf("loadEmail(%v) error = nil", settings)
		}
	}
}
