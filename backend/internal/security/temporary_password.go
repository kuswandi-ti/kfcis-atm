package security

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
)

// TemporaryPasswordVerifier compares the environment-supplied activation secret.
// It is separate from the per-member password hasher used for login.
type TemporaryPasswordVerifier struct{ digest [sha256.Size]byte }

func NewTemporaryPasswordVerifier(secret string) (*TemporaryPasswordVerifier, error) {
	if secret == "" {
		return nil, errors.New("activation temporary password is required")
	}
	return &TemporaryPasswordVerifier{digest: sha256.Sum256([]byte(secret))}, nil
}

func (v *TemporaryPasswordVerifier) Verify(password []byte, _ string, _ uint16) (bool, error) {
	if v == nil {
		return false, errors.New("temporary password verifier unavailable")
	}
	digest := sha256.Sum256(password)
	return subtle.ConstantTimeCompare(v.digest[:], digest[:]) == 1, nil
}

func (*TemporaryPasswordVerifier) String() string   { return "[redacted temporary password]" }
func (*TemporaryPasswordVerifier) GoString() string { return "[redacted temporary password]" }
