package config

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
)

// ActivationOTPConfig holds keys dedicated to OTP verification.
type ActivationOTPConfig struct {
	ActiveVersion uint16
	Keys          map[uint16][]byte
}

// LoadActivationOTPConfig rejects OTP keys reused as password peppers.
func LoadActivationOTPConfig(pepper PasswordPepperConfig) (ActivationOTPConfig, error) {
	local, err := readLocalSettings()
	if err != nil {
		return ActivationOTPConfig{}, err
	}
	return local.loadActivationOTP(pepper)
}

func (s settings) loadActivationOTP(pepper PasswordPepperConfig) (ActivationOTPConfig, error) {
	activeText, err := s.requiredString("AUTH_OTP_HMAC_ACTIVE_VERSION")
	if err != nil {
		return ActivationOTPConfig{}, err
	}
	active, err := strconv.ParseUint(activeText, 10, 16)
	if err != nil || active == 0 || active > 32767 {
		return ActivationOTPConfig{}, errors.New("AUTH_OTP_HMAC_ACTIVE_VERSION must be between 1 and 32767")
	}
	raw, err := s.requiredString("AUTH_OTP_HMAC_KEYS_JSON")
	if err != nil {
		return ActivationOTPConfig{}, err
	}
	var encoded map[string]string
	if json.Unmarshal([]byte(raw), &encoded) != nil || len(encoded) == 0 {
		return ActivationOTPConfig{}, errors.New("AUTH_OTP_HMAC_KEYS_JSON must be a non-empty JSON object")
	}
	keys := make(map[uint16][]byte, len(encoded))
	for text, value := range encoded {
		version, parseErr := strconv.ParseUint(text, 10, 16)
		key, decodeErr := base64.RawStdEncoding.DecodeString(value)
		if parseErr != nil || version == 0 || version > 32767 || decodeErr != nil || len(key) < 32 {
			return ActivationOTPConfig{}, errors.New("invalid OTP HMAC key entry")
		}
		if _, exists := keys[uint16(version)]; exists {
			return ActivationOTPConfig{}, errors.New("duplicate OTP HMAC key version")
		}
		for _, p := range pepper.Keys {
			if bytes.Equal(key, p) {
				return ActivationOTPConfig{}, errors.New("OTP HMAC keys must differ from password peppers")
			}
		}
		keys[uint16(version)] = key
	}
	if _, ok := keys[uint16(active)]; !ok {
		return ActivationOTPConfig{}, errors.New("active OTP HMAC key is unavailable")
	}
	return ActivationOTPConfig{ActiveVersion: uint16(active), Keys: keys}, nil
}

func (ActivationOTPConfig) String() string   { return "[redacted OTP configuration]" }
func (ActivationOTPConfig) GoString() string { return "[redacted OTP configuration]" }
func (ActivationOTPConfig) LogValue() slog.Value {
	return slog.StringValue("[redacted OTP configuration]")
}
