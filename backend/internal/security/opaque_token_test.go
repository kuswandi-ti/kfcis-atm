package security

import "testing"

func TestNewOpaqueTokenHasUniqueHighEntropyEncoding(t *testing.T) {
	first, err := NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("NewOpaqueToken() returned duplicate values")
	}
	if len(first) != 43 {
		t.Fatalf("token length = %d, want 43 base64url characters", len(first))
	}
}

func TestHashOpaqueTokenIsDeterministic(t *testing.T) {
	first := HashOpaqueToken("synthetic-token")
	second := HashOpaqueToken("synthetic-token")
	other := HashOpaqueToken("different-token")
	if first != second || first == other {
		t.Fatal("HashOpaqueToken() did not produce expected stable distinct digests")
	}
}

func TestValidOpaqueToken(t *testing.T) {
	token, err := NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if !ValidOpaqueToken(token) {
		t.Fatal("ValidOpaqueToken() rejected a generated token")
	}
	if ValidOpaqueToken("not-a-reset-token") {
		t.Fatal("ValidOpaqueToken() accepted an invalid token")
	}
}
