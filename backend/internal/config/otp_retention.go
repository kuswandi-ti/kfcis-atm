package config

import (
	"errors"
	"time"
)

// LoadOTPRetentionInterval requires an explicit maintenance schedule.
func LoadOTPRetentionInterval() (time.Duration, error) {
	s, err := readLocalSettings()
	if err != nil {
		return 0, err
	}
	interval, err := s.requiredDuration("OTP_RETENTION_INTERVAL")
	if err != nil || interval <= 0 {
		return 0, errors.New("OTP_RETENTION_INTERVAL must be a positive duration")
	}
	return interval, nil
}
