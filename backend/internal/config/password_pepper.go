package config

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
)

// PasswordPepperConfig holds protected key material for the authentication
// module. Its formatting intentionally never reveals key values.
type PasswordPepperConfig struct {
	ActiveVersion uint16
	Keys          map[uint16][]byte
}

// LoadPasswordPepperConfig reads the password pepper keyring from protected
// process or local environment configuration.
func LoadPasswordPepperConfig() (PasswordPepperConfig, error) {
	local, err := readLocalSettings()
	if err != nil {
		return PasswordPepperConfig{}, err
	}
	return local.loadPasswordPepper()
}

func (s settings) loadPasswordPepper() (PasswordPepperConfig, error) {
	activeText, err := s.requiredString("AUTH_PASSWORD_PEPPER_ACTIVE_VERSION")
	if err != nil {
		return PasswordPepperConfig{}, err
	}
	active, err := strconv.ParseUint(activeText, 10, 16)
	if err != nil || active == 0 || active > 32767 {
		return PasswordPepperConfig{}, errors.New("AUTH_PASSWORD_PEPPER_ACTIVE_VERSION must be an integer between 1 and 32767")
	}

	rawKeys, err := s.requiredString("AUTH_PASSWORD_PEPPER_KEYS_JSON")
	if err != nil {
		return PasswordPepperConfig{}, err
	}
	encodedKeys := make(map[string]string)
	if err := json.Unmarshal([]byte(rawKeys), &encodedKeys); err != nil || len(encodedKeys) == 0 {
		return PasswordPepperConfig{}, errors.New("AUTH_PASSWORD_PEPPER_KEYS_JSON must be a non-empty JSON object")
	}

	keys := make(map[uint16][]byte, len(encodedKeys))
	for versionText, encoded := range encodedKeys {
		version, parseErr := strconv.ParseUint(versionText, 10, 16)
		if parseErr != nil || version == 0 || version > 32767 || encoded == "" {
			return PasswordPepperConfig{}, errors.New("AUTH_PASSWORD_PEPPER_KEYS_JSON contains an invalid key entry")
		}
		key, decodeErr := base64.RawStdEncoding.DecodeString(encoded)
		if decodeErr != nil || len(key) < 32 {
			return PasswordPepperConfig{}, errors.New("password pepper keys must be raw base64 and contain at least 32 bytes")
		}
		if _, exists := keys[uint16(version)]; exists {
			return PasswordPepperConfig{}, errors.New("password pepper keyring contains duplicate numeric versions")
		}
		keys[uint16(version)] = key
	}
	if _, ok := keys[uint16(active)]; !ok {
		return PasswordPepperConfig{}, errors.New("active password pepper version is absent from the keyring")
	}
	return PasswordPepperConfig{ActiveVersion: uint16(active), Keys: keys}, nil
}

func (PasswordPepperConfig) String() string {
	return "[redacted password pepper configuration]"
}

func (PasswordPepperConfig) GoString() string {
	return "[redacted password pepper configuration]"
}

func (PasswordPepperConfig) LogValue() slog.Value {
	return slog.StringValue("[redacted password pepper configuration]")
}
