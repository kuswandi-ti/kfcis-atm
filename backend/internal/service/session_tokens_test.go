package service

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

func TestIssueSessionTokens(t *testing.T) {
	now := time.Date(2026, 12, 26, 1, 2, 3, 0, time.UTC)
	tokens, err := issueSessionTokens(now)
	if err != nil {
		t.Fatal(err)
	}
	if tokens.TokenType != "Bearer" || tokens.AccessToken == "" || tokens.RefreshToken == "" || tokens.AccessToken == tokens.RefreshToken || tokens.AccessHash != security.HashOpaqueToken(tokens.AccessToken) || tokens.RefreshHash != security.HashOpaqueToken(tokens.RefreshToken) {
		t.Fatal("invalid token material")
	}
	if !tokens.AccessTokenExpiresAt.Equal(now.Add(15*time.Minute)) || !tokens.RefreshTokenExpiresAt.Equal(now.Add(30*24*time.Hour)) {
		t.Fatal("incorrect expiry")
	}
	encoded, err := json.Marshal(tokens)
	if err != nil || strings.Contains(string(encoded), "AccessHash") || strings.Contains(string(encoded), "RefreshHash") {
		t.Fatal("token digest exposed in JSON")
	}
	if _, err := issueSessionTokens(time.Time{}); err == nil {
		t.Fatal("zero time accepted")
	}
}
