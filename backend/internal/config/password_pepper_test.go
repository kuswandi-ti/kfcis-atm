package config

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestLoadPasswordPepper(t *testing.T) {
	keyOne := bytes.Repeat([]byte{0x1}, 32)
	keyTwo := bytes.Repeat([]byte{0x2}, 32)
	cfg, err := (settings{
		"AUTH_PASSWORD_PEPPER_ACTIVE_VERSION": "2",
		"AUTH_PASSWORD_PEPPER_KEYS_JSON": fmt.Sprintf(
			"{\"1\":\"%s\",\"2\":\"%s\"}",
			base64.RawStdEncoding.EncodeToString(keyOne),
			base64.RawStdEncoding.EncodeToString(keyTwo),
		),
	}).loadPasswordPepper()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ActiveVersion != 2 || !bytes.Equal(cfg.Keys[1], keyOne) || !bytes.Equal(cfg.Keys[2], keyTwo) {
		t.Fatal("password pepper keyring values did not load as configured")
	}
}

func TestLoadPasswordPepperRejectsInvalidConfiguration(t *testing.T) {
	validKey := base64.RawStdEncoding.EncodeToString(bytes.Repeat([]byte{0x3}, 32))
	tests := []struct {
		name     string
		settings settings
	}{
		{name: "missing active version", settings: settings{"AUTH_PASSWORD_PEPPER_KEYS_JSON": "{\"1\":\"" + validKey + "\"}"}},
		{name: "zero active version", settings: settings{"AUTH_PASSWORD_PEPPER_ACTIVE_VERSION": "0", "AUTH_PASSWORD_PEPPER_KEYS_JSON": "{\"1\":\"" + validKey + "\"}"}},
		{name: "invalid active version", settings: settings{"AUTH_PASSWORD_PEPPER_ACTIVE_VERSION": "bad", "AUTH_PASSWORD_PEPPER_KEYS_JSON": "{\"1\":\"" + validKey + "\"}"}},
		{name: "malformed keyring", settings: settings{"AUTH_PASSWORD_PEPPER_ACTIVE_VERSION": "1", "AUTH_PASSWORD_PEPPER_KEYS_JSON": "not-json"}},
		{name: "missing active key", settings: settings{"AUTH_PASSWORD_PEPPER_ACTIVE_VERSION": "2", "AUTH_PASSWORD_PEPPER_KEYS_JSON": "{\"1\":\"" + validKey + "\"}"}},
		{name: "invalid key encoding", settings: settings{"AUTH_PASSWORD_PEPPER_ACTIVE_VERSION": "1", "AUTH_PASSWORD_PEPPER_KEYS_JSON": "{\"1\":\"not base64!\"}"}},
		{name: "short key", settings: settings{"AUTH_PASSWORD_PEPPER_ACTIVE_VERSION": "1", "AUTH_PASSWORD_PEPPER_KEYS_JSON": "{\"1\":\"" + base64.RawStdEncoding.EncodeToString(bytes.Repeat([]byte{0x4}, 31)) + "\"}"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := test.settings.loadPasswordPepper(); err == nil {
				t.Fatal("loadPasswordPepper() error = nil, want error")
			}
		})
	}
}

func TestPasswordPepperConfigRedactsKeys(t *testing.T) {
	secret := strings.Repeat("s", 48)
	cfg := PasswordPepperConfig{ActiveVersion: 1, Keys: map[uint16][]byte{1: []byte(secret)}}
	for _, formatted := range []string{cfg.String(), cfg.GoString(), fmt.Sprintf("%v", cfg), fmt.Sprintf("%#v", cfg)} {
		if strings.Contains(formatted, secret) {
			t.Fatalf("formatted config exposed secret: %q", formatted)
		}
	}
	var logger strings.Builder
	log := slog.New(slog.NewTextHandler(&logger, nil))
	log.Info("config", "password_pepper", cfg)
	if strings.Contains(logger.String(), secret) {
		t.Fatal("slog exposed password pepper material")
	}
}
