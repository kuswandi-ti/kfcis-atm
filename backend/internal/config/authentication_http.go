package config

import (
	"errors"
	"time"
)

// AuthenticationHTTPConfig contains explicitly supplied server timeouts.
type AuthenticationHTTPConfig struct {
	RequestTimeout    time.Duration
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

func LoadAuthenticationHTTPConfig() (AuthenticationHTTPConfig, error) {
	s, err := readLocalSettings()
	if err != nil {
		return AuthenticationHTTPConfig{}, err
	}
	var c AuthenticationHTTPConfig
	if c.RequestTimeout, err = s.requiredDuration("AUTH_REQUEST_TIMEOUT"); err != nil {
		return c, err
	}
	if c.ReadHeaderTimeout, err = s.requiredDuration("HTTP_READ_HEADER_TIMEOUT"); err != nil {
		return c, err
	}
	if c.IdleTimeout, err = s.requiredDuration("HTTP_IDLE_TIMEOUT"); err != nil {
		return c, err
	}
	if c.ShutdownTimeout, err = s.requiredDuration("HTTP_SHUTDOWN_TIMEOUT"); err != nil {
		return c, err
	}
	if c.RequestTimeout <= 0 || c.ReadHeaderTimeout <= 0 || c.IdleTimeout <= 0 || c.ShutdownTimeout <= 0 {
		return AuthenticationHTTPConfig{}, errors.New("authentication HTTP timeouts must be positive")
	}
	return c, nil
}
