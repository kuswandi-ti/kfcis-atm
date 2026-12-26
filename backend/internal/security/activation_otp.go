package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
)

// ActivationOTPHasher binds OTP digests to an activation and a key version.
type ActivationOTPHasher struct {
	active uint16
	keys   map[uint16][]byte
}

func NewActivationOTPHasher(active uint16, keys map[uint16][]byte) (*ActivationOTPHasher, error) {
	if active == 0 || active > 32767 {
		return nil, errors.New("invalid OTP key version")
	}
	cloned := make(map[uint16][]byte, len(keys))
	for version, key := range keys {
		if version == 0 || version > 32767 || len(key) < 32 {
			return nil, errors.New("invalid OTP keyring")
		}
		cloned[version] = append([]byte(nil), key...)
	}
	if _, ok := cloned[active]; !ok {
		return nil, errors.New("active OTP key is unavailable")
	}
	return &ActivationOTPHasher{active: active, keys: cloned}, nil
}

// NewActivationOTP generates a uniformly distributed six-digit string.
func NewActivationOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", errors.New("generate activation OTP")
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// Digest returns the digest and key version to store with an OTP issuance.
func (h *ActivationOTPHasher) Digest(activationID, otp string) ([sha256.Size]byte, uint16, error) {
	if h == nil {
		return [sha256.Size]byte{}, 0, errors.New("OTP hasher is required")
	}
	digest, err := h.digest(h.active, activationID, otp)
	return digest, h.active, err
}

// Verify compares the digest using the key version recorded at issuance.
func (h *ActivationOTPHasher) Verify(version uint16, activationID, otp string, expected [sha256.Size]byte) (bool, error) {
	if h == nil {
		return false, errors.New("OTP hasher is required")
	}
	actual, err := h.digest(version, activationID, otp)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(actual[:], expected[:]) == 1, nil
}

func (h *ActivationOTPHasher) digest(version uint16, activationID, otp string) ([sha256.Size]byte, error) {
	key, ok := h.keys[version]
	if !ok || activationID == "" || len(otp) != 6 {
		return [sha256.Size]byte{}, errors.New("invalid OTP verification input")
	}
	for _, c := range otp {
		if c < '0' || c > '9' {
			return [sha256.Size]byte{}, errors.New("invalid OTP verification input")
		}
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("kfcis:activation-otp:v1\x00"))
	mac.Write([]byte(activationID))
	mac.Write([]byte{0})
	mac.Write([]byte(otp))
	var result [sha256.Size]byte
	copy(result[:], mac.Sum(nil))
	return result, nil
}
