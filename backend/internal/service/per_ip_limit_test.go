package service

import (
	"errors"
	"testing"
	"time"
)

func TestDevelopmentIPLimitRefillAndCapacity(t *testing.T) {
	if _, err := NewDevelopmentIPLimit("production", 1); err == nil {
		t.Fatal("production accepted")
	}
	limit, _ := NewDevelopmentIPLimit("development", 1)
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	limit.now = func() time.Time { return now }
	for i := 0; i < 60; i++ {
		ok, err := limit.Allow("127.0.0.1")
		if err != nil || !ok {
			t.Fatalf("request %d unexpectedly rejected", i)
		}
	}
	if ok, err := limit.Allow("127.0.0.1"); err != nil || ok {
		t.Fatal("burst limit not applied")
	}
	if ok, err := limit.Allow("::1"); ok || !errors.Is(err, ErrRateLimitUnavailable) {
		t.Fatal("capacity did not fail closed")
	}
	now = now.Add(time.Second)
	if ok, err := limit.Allow("127.0.0.1"); err != nil || !ok {
		t.Fatal("token did not refill")
	}
	now = now.Add(-2 * time.Second)
	if ok, err := limit.Allow("127.0.0.1"); ok || !errors.Is(err, ErrRateLimitUnavailable) {
		t.Fatal("clock rollback did not fail closed")
	}
}
