package security

import (
	"bytes"
	"strings"
	"testing"
)

func TestPasswordHasherRoundTripAndPepperVersion(t *testing.T) {
	key := bytes.Repeat([]byte{0x6a}, 32)
	hasher, err := NewPasswordHasher(3, map[uint16][]byte{3: key})
	if err != nil {
		t.Fatal(err)
	}

	encoded, version, err := hasher.Hash([]byte("correct horse battery staple"))
	if err != nil {
		t.Fatal(err)
	}
	if version != 3 {
		t.Fatalf("pepper version = %d, want 3", version)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("unexpected PHC encoding %q", encoded)
	}

	matched, err := hasher.Verify([]byte("correct horse battery staple"), encoded, version)
	if err != nil || !matched {
		t.Fatalf("Verify(correct password) = (%t, %v), want (true, nil)", matched, err)
	}
	matched, err = hasher.Verify([]byte("wrong password"), encoded, version)
	if err != nil || matched {
		t.Fatalf("Verify(wrong password) = (%t, %v), want (false, nil)", matched, err)
	}
}

func TestPasswordHasherUsesRecordedPepperVersion(t *testing.T) {
	oldKey := bytes.Repeat([]byte{0x11}, 32)
	newKey := bytes.Repeat([]byte{0x22}, 32)
	oldHasher, err := NewPasswordHasher(1, map[uint16][]byte{1: oldKey})
	if err != nil {
		t.Fatal(err)
	}
	encoded, version, err := oldHasher.Hash([]byte("test-password"))
	if err != nil {
		t.Fatal(err)
	}

	rotated, err := NewPasswordHasher(2, map[uint16][]byte{1: oldKey, 2: newKey})
	if err != nil {
		t.Fatal(err)
	}
	matched, err := rotated.Verify([]byte("test-password"), encoded, version)
	if err != nil || !matched {
		t.Fatalf("Verify(old pepper) = (%t, %v), want (true, nil)", matched, err)
	}
	needsRehash, err := rotated.NeedsRehash(encoded, version)
	if err != nil || !needsRehash {
		t.Fatalf("NeedsRehash(old pepper) = (%t, %v), want (true, nil)", needsRehash, err)
	}
}

func TestNewPasswordHasherRejectsInvalidKeyring(t *testing.T) {
	tests := []struct {
		name          string
		activeVersion uint16
		keys          map[uint16][]byte
	}{
		{name: "zero active version", activeVersion: 0, keys: map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)}},
		{name: "missing active version", activeVersion: 2, keys: map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)}},
		{name: "short active key", activeVersion: 1, keys: map[uint16][]byte{1: bytes.Repeat([]byte{1}, 31)}},
		{name: "invalid previous key", activeVersion: 2, keys: map[uint16][]byte{1: []byte("short"), 2: bytes.Repeat([]byte{2}, 32)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewPasswordHasher(test.activeVersion, test.keys); err == nil {
				t.Fatal("NewPasswordHasher() error = nil, want error")
			}
		})
	}
}

func TestPasswordHasherRejectsUnsupportedStoredHashes(t *testing.T) {
	hasher, err := NewPasswordHasher(1, map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	for _, encoded := range []string{
		"",
		"$argon2i$v=19$m=19456,t=2,p=1$c2FsdA$Y2hhbmdl",
		"$argon2id$v=19$m=999999999,t=2,p=1$c2FsdA$Y2hhbmdl",
		"$argon2id$v=19$m=19456,t=2,p=1$c2FsdA$Y2hhbmdl",
	} {
		if _, err := hasher.Verify([]byte("password"), encoded, 1); err == nil {
			t.Errorf("Verify(%q) error = nil, want error", encoded)
		}
	}
}

func TestPasswordHasherRequiresKnownPepperVersion(t *testing.T) {
	hasher, err := NewPasswordHasher(2, map[uint16][]byte{2: bytes.Repeat([]byte{2}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hasher.Verify([]byte("password"), "$argon2id$v=19$m=19456,t=2,p=1$c2FsdA$Y2hhbmdl", 1); err == nil {
		t.Fatal("Verify() error = nil, want unknown pepper version error")
	}
}
