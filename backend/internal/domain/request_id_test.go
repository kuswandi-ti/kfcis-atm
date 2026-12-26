package domain

import (
	"context"
	"testing"
)

func TestRequestIDContextIsolation(t *testing.T) {
	base := context.Background()
	one := WithRequestID(base, "request-one")
	two := WithRequestID(base, "request-two")
	child, cancel := context.WithCancel(one)
	cancel()
	if RequestID(base) != "" || RequestID(one) != "request-one" || RequestID(two) != "request-two" || RequestID(child) != "request-one" {
		t.Fatal("request ID leaked between contexts or was lost in a child")
	}
}
