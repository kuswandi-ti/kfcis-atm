package config

import (
	"errors"
	"net/url"
	"strings"
)

// LoadPasswordResetLinkBaseURL reads the configured reset-link destination.
func LoadPasswordResetLinkBaseURL() (string, error) {
	local, err := readLocalSettings()
	if err != nil {
		return "", err
	}
	value, _ := local.lookup("AUTH_PASSWORD_RESET_LINK_BASE_URL")
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return "", errors.New("AUTH_PASSWORD_RESET_LINK_BASE_URL must be absolute and must not contain credentials or a fragment")
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" && parsed.Scheme != "kfcis" {
		return "", errors.New("AUTH_PASSWORD_RESET_LINK_BASE_URL has an unsupported scheme")
	}
	if parsed.Scheme == "http" && parsed.Hostname() != "localhost" && parsed.Hostname() != "127.0.0.1" && parsed.Hostname() != "::1" {
		return "", errors.New("HTTP reset-link URL is limited to local Development hosts")
	}
	return value, nil
}
