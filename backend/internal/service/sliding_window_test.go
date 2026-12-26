package service

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSlidingWindowAtomicLimitsAndExpiration(t *testing.T) {
	limiter, _ := NewLocalSlidingWindow(3)
	now := time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC)
	limits := []SlidingWindowLimit{{Key: "global", MaxRequests: 2, Window: time.Minute}, {Key: "client", MaxRequests: 1, Window: time.Minute}}
	if ok, err := limiter.Allow(now, limits); !ok || err != nil {
		t.Fatal("first request denied")
	}
	if ok, err := limiter.Allow(now, limits); ok || err != nil {
		t.Fatal("client limit not enforced")
	}
	if ok, err := limiter.Allow(now, []SlidingWindowLimit{{Key: "global", MaxRequests: 2, Window: time.Minute}}); !ok || err != nil {
		t.Fatal("denied request consumed global quota")
	}
	if ok, err := limiter.Allow(now.Add(time.Minute), limits); !ok || err != nil {
		t.Fatal("expired window was not cleared")
	}
	if ok, err := limiter.Allow(now, limits); ok || !errors.Is(err, ErrRateLimitUnavailable) {
		t.Fatal("clock rollback did not fail closed")
	}
}

func TestSlidingWindowConcurrencyAndCapacity(t *testing.T) {
	limiter, _ := NewLocalSlidingWindow(1)
	now := time.Now()
	var passed atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := limiter.Allow(now, []SlidingWindowLimit{{Key: "global", MaxRequests: 3, Window: time.Minute}})
			if err != nil {
				t.Error(err)
			}
			if ok {
				passed.Add(1)
			}
		}()
	}
	wg.Wait()
	if passed.Load() != 3 {
		t.Fatalf("allowed %d requests, want 3", passed.Load())
	}
	if ok, err := limiter.Allow(now, []SlidingWindowLimit{{Key: "another", MaxRequests: 1, Window: time.Minute}}); ok || !errors.Is(err, ErrRateLimitUnavailable) {
		t.Fatal("capacity limit did not fail closed")
	}
}
