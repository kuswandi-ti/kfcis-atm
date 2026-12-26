package security

import (
	"bytes"
	"testing"
)

func TestActivationOTPBoundToActivationAndKey(t *testing.T) {
	h, err := NewActivationOTPHasher(1, map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	digest, version, err := h.Digest("activation-a", "001234")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		activation, otp string
		want            bool
	}{
		{"activation-a", "001234", true}, {"activation-b", "001234", false}, {"activation-a", "001235", false},
	} {
		got, err := h.Verify(version, tc.activation, tc.otp, digest)
		if err != nil || got != tc.want {
			t.Fatalf("Verify() = %v, %v; want %v", got, err, tc.want)
		}
	}
	if _, err := h.Verify(2, "activation-a", "001234", digest); err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestNewActivationOTPFormat(t *testing.T) {
	for i := 0; i < 20; i++ {
		otp, err := NewActivationOTP()
		if err != nil || len(otp) != 6 {
			t.Fatalf("invalid OTP length or error: %v", err)
		}
		for _, c := range otp {
			if c < '0' || c > '9' {
				t.Fatal("non-numeric OTP")
			}
		}
	}
}
