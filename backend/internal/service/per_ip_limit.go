package service

import (
	"errors"
	"sync"
	"time"
)

type ipBucket struct {
	credit time.Duration
	last   time.Time
}

// DevelopmentIPLimit enforces the approved general endpoint limit per peer.
// It is local state and may only be used in single-instance Development.
type DevelopmentIPLimit struct {
	mu       sync.Mutex
	buckets  map[string]ipBucket
	capacity int
	now      func() time.Time
}

func NewDevelopmentIPLimit(environment string, capacity int) (*DevelopmentIPLimit, error) {
	if environment != "development" || capacity <= 0 {
		return nil, errors.New("single-instance development and positive capacity are required")
	}
	return &DevelopmentIPLimit{buckets: make(map[string]ipBucket), capacity: capacity, now: time.Now}, nil
}

// Allow grants one of 60 tokens replenished at one token per second.
func (l *DevelopmentIPLimit) Allow(key string) (bool, error) {
	if l == nil || key == "" {
		return false, ErrRateLimitUnavailable
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.now == nil || l.buckets == nil || l.capacity <= 0 {
		return false, ErrRateLimitUnavailable
	}
	now := l.now()
	if now.IsZero() {
		return false, ErrRateLimitUnavailable
	}
	for k, b := range l.buckets {
		if !now.Before(b.last) && now.Sub(b.last) >= time.Minute {
			delete(l.buckets, k)
		}
	}
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= l.capacity {
			return false, ErrRateLimitUnavailable
		}
		b.credit = time.Minute
		b.last = now
	} else {
		if now.Before(b.last) {
			return false, ErrRateLimitUnavailable
		}
		elapsed := now.Sub(b.last)
		if elapsed >= time.Minute-b.credit {
			b.credit = time.Minute
		} else {
			b.credit += elapsed
		}
		b.last = now
	}
	if b.credit < time.Second {
		l.buckets[key] = b
		return false, nil
	}
	b.credit -= time.Second
	l.buckets[key] = b
	return true, nil
}
