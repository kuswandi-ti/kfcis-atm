package config

import (
	"testing"
	"time"
)

func TestLoadOTPRetentionInterval(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  time.Duration
		valid bool
	}{
		{"24h", 24 * time.Hour, true}, {"0s", 0, false}, {"-1h", 0, false}, {"invalid", 0, false},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("OTP_RETENTION_INTERVAL", tc.value)
			got, err := LoadOTPRetentionInterval()
			if (err == nil) != tc.valid || (tc.valid && got != tc.want) {
				t.Fatalf("interval=%v error=%v", got, err)
			}
		})
	}
}
