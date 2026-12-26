package config

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func TestActivationOTPConfig(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	encoded := base64.RawStdEncoding.EncodeToString(key)
	s := settings{"AUTH_OTP_HMAC_ACTIVE_VERSION": "1", "AUTH_OTP_HMAC_KEYS_JSON": fmt.Sprintf(`{"1":"%s"}`, encoded)}
	cfg, err := s.loadActivationOTP(PasswordPepperConfig{Keys: map[uint16][]byte{1: bytes.Repeat([]byte{8}, 32)}})
	if err != nil || cfg.ActiveVersion != 1 || !bytes.Equal(cfg.Keys[1], key) {
		t.Fatal("valid OTP key failed to load")
	}
	if strings.Contains(fmt.Sprintf("%#v", cfg), encoded) {
		t.Fatal("OTP configuration disclosed key")
	}
	if _, err := s.loadActivationOTP(PasswordPepperConfig{Keys: map[uint16][]byte{2: key}}); err == nil {
		t.Fatal("shared password pepper accepted")
	}
	s["AUTH_OTP_HMAC_ACTIVE_VERSION"] = "32768"
	if _, err := s.loadActivationOTP(PasswordPepperConfig{}); err == nil {
		t.Fatal("out-of-range key version accepted")
	}
}
