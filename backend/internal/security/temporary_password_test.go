package security

import (
	"fmt"
	"strings"
	"testing"
)

func TestTemporaryPasswordVerifier(t *testing.T) {
	if _, err := NewTemporaryPasswordVerifier(""); err == nil {
		t.Fatal("empty secret accepted")
	}
	v, err := NewTemporaryPasswordVerifier("synthetic-shared-secret")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		input string
		want  bool
	}{{"synthetic-shared-secret", true}, {"incorrect", false}, {"", false}} {
		got, err := v.Verify([]byte(tc.input), "ignored", 0)
		if err != nil || got != tc.want {
			t.Fatalf("verification result=%v error=%v", got, err)
		}
	}
	if strings.Contains(fmt.Sprintf("%v %#v", v, v), "synthetic-shared-secret") {
		t.Fatal("secret disclosed")
	}
}
