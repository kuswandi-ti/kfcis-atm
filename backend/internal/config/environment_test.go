package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadEnvironmentUsesLocalFileWhenUnset(t *testing.T) {
	t.Chdir(t.TempDir())
	unsetEnvironment(t, "APP_ENV")
	t.Setenv("DB_HOST", "process-db.example.invalid")
	exampleFile := writeEnvironmentFile(t, "\ufeff# Local settings\r\nAPP_ENV=development\r\nDB_HOST=ignored.example.invalid\r\n")

	if got, err := LoadEnvironment(); err != nil || got != "development" {
		t.Fatalf("LoadEnvironment() = (%q, %v), want development", got, err)
	}
	if err := os.WriteFile(exampleFile, []byte("APP_ENV=production\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadEnvironment(); err != nil || got != "production" {
		t.Fatalf("LoadEnvironment() = (%q, %v), want production", got, err)
	}
	if got := os.Getenv("DB_HOST"); got != "process-db.example.invalid" {
		t.Fatal("LoadEnvironment() changed DB_HOST")
	}
}

func TestLoadEnvironmentProcessValueTakesPrecedence(t *testing.T) {
	t.Chdir(t.TempDir())
	writeEnvironmentFile(t, "APP_ENV=production\n")
	t.Setenv("APP_ENV", "development")
	if got, err := LoadEnvironment(); err != nil || got != "development" {
		t.Fatalf("LoadEnvironment() = (%q, %v), want development", got, err)
	}

	t.Setenv("APP_ENV", "")
	if got, err := LoadEnvironment(); got != "" || err == nil {
		t.Fatalf("LoadEnvironment() = (%q, %v), want an error for explicit empty APP_ENV", got, err)
	}
}

func TestLoadEnvironmentRejectsInvalidLocalFile(t *testing.T) {
	for _, tc := range []struct {
		name    string
		content string
	}{
		{name: "missing file"},
		{name: "missing setting", content: "# APP_ENV=production\nDB_NAME=example\n"},
		{name: "empty setting", content: "APP_ENV=\n"},
		{name: "invalid setting", content: "APP_ENV=staging\n"},
		{name: "duplicate setting", content: "APP_ENV=development\nAPP_ENV=production\n"},
		{name: "malformed setting", content: "APP_ENV=development\ninvalid setting\n"},
		{name: "unclosed quoted value", content: "APP_ENV='synthetic-fragment\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			unsetEnvironment(t, "APP_ENV")
			if tc.content != "" {
				writeEnvironmentFile(t, tc.content)
			}
			if got, err := LoadEnvironment(); got != "" || err == nil {
				t.Fatalf("LoadEnvironment() = (%q, %v), want an error", got, err)
			} else if strings.Contains(err.Error(), "synthetic-fragment") {
				t.Fatal("LoadEnvironment() error exposed the contents of the local file")
			}
		})
	}
}

func writeEnvironmentFile(t *testing.T, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(environmentFile), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(environmentFile, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return environmentFile
}
