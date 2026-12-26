package config

import "testing"

func TestLoadActivationTemporaryPassword(t *testing.T) {
	t.Setenv("AUTH_ACTIVATION_TEMPORARY_PASSWORD", "")
	if _, err := LoadActivationTemporaryPassword(); err == nil {
		t.Fatal("empty temporary password accepted")
	}
	t.Setenv("AUTH_ACTIVATION_TEMPORARY_PASSWORD", "synthetic")
	value, err := LoadActivationTemporaryPassword()
	if err != nil || value != "synthetic" {
		t.Fatal("configured temporary password not loaded")
	}
}
