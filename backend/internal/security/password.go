package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	passwordMemoryKiB = 19 * 1024
	passwordTime      = 2
	passwordThreads   = 1
	passwordSaltSize  = 16
	passwordHashSize  = 32
	maxPasswordPHC    = 512
)

var passwordDomain = []byte("kfcis:password-pepper:v1\x00")

// PasswordHasher applies a versioned HMAC pepper before the project's
// Argon2id password hash. Key material must come from protected configuration.
type PasswordHasher struct {
	activeVersion uint16
	keys          map[uint16][]byte
}

// NewPasswordHasher validates a pepper keyring without retaining caller-owned
// byte slices.
func NewPasswordHasher(activeVersion uint16, keys map[uint16][]byte) (*PasswordHasher, error) {
	if activeVersion == 0 || activeVersion > 32767 {
		return nil, errors.New("active password pepper version must fit SQL Server smallint")
	}
	activeKey, ok := keys[activeVersion]
	if !ok || len(activeKey) < sha256.Size {
		return nil, errors.New("active password pepper key must contain at least 32 bytes")
	}

	cloned := make(map[uint16][]byte, len(keys))
	for version, key := range keys {
		if version == 0 || version > 32767 || len(key) < sha256.Size {
			return nil, errors.New("password pepper keys must have versions from 1 to 32767 and contain at least 32 bytes")
		}
		cloned[version] = append([]byte(nil), key...)
	}
	return &PasswordHasher{activeVersion: activeVersion, keys: cloned}, nil
}

// Hash returns a PHC-encoded Argon2id hash and the pepper version required to
// verify it. Callers store the two values together and never store the key.
func (h *PasswordHasher) Hash(password []byte) (string, uint16, error) {
	if h == nil {
		return "", 0, errors.New("password hasher is required")
	}
	if len(password) == 0 {
		return "", 0, errors.New("password must not be empty")
	}

	salt := make([]byte, passwordSaltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", 0, fmt.Errorf("generate password salt: %w", err)
	}
	prehash := h.pepper(password, h.activeVersion)
	hash := argon2.IDKey(prehash, salt, passwordTime, passwordMemoryKiB, passwordThreads, passwordHashSize)
	clear(prehash)

	encoded := fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		passwordMemoryKiB,
		passwordTime,
		passwordThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
	clear(hash)
	return encoded, h.activeVersion, nil
}

// Verify checks a stored PHC hash with its recorded pepper version.
func (h *PasswordHasher) Verify(password []byte, encoded string, pepperVersion uint16) (bool, error) {
	if h == nil {
		return false, errors.New("password hasher is required")
	}
	if len(password) == 0 {
		return false, errors.New("password must not be empty")
	}
	key, ok := h.keys[pepperVersion]
	if !ok {
		return false, errors.New("password pepper version is unavailable")
	}
	params, salt, expected, err := parsePasswordPHC(encoded)
	if err != nil {
		return false, err
	}

	prehash := hmacPassword(key, password)
	actual := argon2.IDKey(prehash, salt, params.time, params.memoryKiB, params.threads, uint32(len(expected)))
	clear(prehash)
	match := subtle.ConstantTimeCompare(actual, expected) == 1
	clear(actual)
	clear(expected)
	clear(salt)
	return match, nil
}

// NeedsRehash reports whether a valid stored hash should be upgraded after
// successful verification.
func (h *PasswordHasher) NeedsRehash(encoded string, pepperVersion uint16) (bool, error) {
	if h == nil {
		return false, errors.New("password hasher is required")
	}
	params, salt, hash, err := parsePasswordPHC(encoded)
	if err != nil {
		return false, err
	}
	clear(salt)
	clear(hash)
	return pepperVersion != h.activeVersion ||
		params.memoryKiB < passwordMemoryKiB ||
		params.time < passwordTime ||
		params.threads < passwordThreads, nil
}

func (h *PasswordHasher) pepper(password []byte, version uint16) []byte {
	return hmacPassword(h.keys[version], password)
}

func hmacPassword(key, password []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(passwordDomain)
	_, _ = mac.Write(password)
	return mac.Sum(nil)
}

type passwordPHCParams struct {
	memoryKiB uint32
	time      uint32
	threads   uint8
}

func parsePasswordPHC(encoded string) (passwordPHCParams, []byte, []byte, error) {
	if len(encoded) == 0 || len(encoded) > maxPasswordPHC {
		return passwordPHCParams{}, nil, nil, errors.New("password hash has invalid length")
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return passwordPHCParams{}, nil, nil, errors.New("password hash has unsupported PHC format")
	}

	values := make(map[string]string, 3)
	for _, item := range strings.Split(parts[3], ",") {
		key, value, ok := strings.Cut(item, "=")
		if !ok || key == "" || value == "" {
			return passwordPHCParams{}, nil, nil, errors.New("password hash has invalid Argon2id parameters")
		}
		if _, duplicate := values[key]; duplicate {
			return passwordPHCParams{}, nil, nil, errors.New("password hash has duplicate Argon2id parameters")
		}
		values[key] = value
	}
	if len(values) != 3 {
		return passwordPHCParams{}, nil, nil, errors.New("password hash has incomplete Argon2id parameters")
	}

	memory, err := strconv.ParseUint(values["m"], 10, 32)
	if err != nil || memory < 8*1024 || memory > 64*1024 {
		return passwordPHCParams{}, nil, nil, errors.New("password hash memory parameter is outside supported bounds")
	}
	timeCost, err := strconv.ParseUint(values["t"], 10, 32)
	if err != nil || timeCost == 0 || timeCost > 4 {
		return passwordPHCParams{}, nil, nil, errors.New("password hash time parameter is outside supported bounds")
	}
	threads, err := strconv.ParseUint(values["p"], 10, 8)
	if err != nil || threads == 0 || threads > 4 {
		return passwordPHCParams{}, nil, nil, errors.New("password hash parallelism is outside supported bounds")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < passwordSaltSize || len(salt) > 64 {
		return passwordPHCParams{}, nil, nil, errors.New("password hash salt is invalid")
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(hash) < 16 || len(hash) > 64 {
		clear(salt)
		return passwordPHCParams{}, nil, nil, errors.New("password hash output is invalid")
	}

	return passwordPHCParams{memoryKiB: uint32(memory), time: uint32(timeCost), threads: uint8(threads)}, salt, hash, nil
}
