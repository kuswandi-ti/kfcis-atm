package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

const opaqueTokenSize = 32

// NewOpaqueToken returns 256 bits of cryptographically random bearer material.
// Callers must persist only HashOpaqueToken(token), never the token itself.
func NewOpaqueToken() (string, error) {
	value := make([]byte, opaqueTokenSize)
	if _, err := rand.Read(value); err != nil {
		return "", errors.New("generate opaque token")
	}
	token := base64.RawURLEncoding.EncodeToString(value)
	clear(value)
	return token, nil
}

// HashOpaqueToken returns the fixed-size digest used for lookup and storage of
// high-entropy opaque credentials and session tokens.
func HashOpaqueToken(token string) [sha256.Size]byte {
	return sha256.Sum256([]byte(token))
}
