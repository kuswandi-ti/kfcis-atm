package service

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDevelopmentGlobalLimitBurstAndRefill(t *testing.T) {
	if _, err := NewDevelopmentGlobalLimit("production"); err == nil {
		t.Fatal("production accepted")
	}
	l, _ := NewDevelopmentGlobalLimit("development")
	now := time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC)
	current := now
	l.now = func() time.Time { return current }
	for i := 0; i < 20; i++ {
		if ok, err := l.Allow(); !ok || err != nil {
			t.Fatalf("burst request %d rejected", i)
		}
	}
	if ok, err := l.Allow(); ok || err != nil {
		t.Fatal("burst limit not enforced")
	}
	current = now.Add(199 * time.Millisecond)
	if ok, err := l.Allow(); ok || err != nil {
		t.Fatal("token refilled too early")
	}
	current = now.Add(200 * time.Millisecond)
	if ok, err := l.Allow(); !ok || err != nil {
		t.Fatal("token not refilled after 200ms")
	}
	current = now
	if ok, err := l.Allow(); ok || !errors.Is(err, ErrRateLimitUnavailable) {
		t.Fatal("clock rollback did not fail closed")
	}
}

func TestDevelopmentGlobalLimitConcurrentRequests(t *testing.T) {
	l, _ := NewDevelopmentGlobalLimit("development")
	now := time.Now()
	l.now = func() time.Time { return now }
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := l.Allow()
			if err != nil {
				t.Error(err)
			}
			if ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if allowed.Load() != 20 {
		t.Fatalf("allowed %d, want 20", allowed.Load())
	}
}
