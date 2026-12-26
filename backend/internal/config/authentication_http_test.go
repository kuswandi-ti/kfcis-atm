package config

import (
	"testing"
	"time"
)

func TestAuthenticationHTTPTimeouts(t *testing.T) {
	keys := []string{"AUTH_REQUEST_TIMEOUT", "HTTP_READ_HEADER_TIMEOUT", "HTTP_IDLE_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT"}
	for _, key := range keys {
		t.Setenv(key, "10s")
	}
	cfg, err := LoadAuthenticationHTTPConfig()
	if err != nil || cfg.RequestTimeout != 10*time.Second || cfg.ReadHeaderTimeout != 10*time.Second || cfg.IdleTimeout != 10*time.Second || cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("timeouts did not load: %v", err)
	}
	for _, key := range keys {
		for _, value := range []string{"", "invalid", "0s", "-1s"} {
			t.Run(key+"/"+value, func(t *testing.T) {
				t.Setenv(key, value)
				if _, err := LoadAuthenticationHTTPConfig(); err == nil {
					t.Fatal("invalid or missing timeout accepted")
				}
			})
		}
	}
}
