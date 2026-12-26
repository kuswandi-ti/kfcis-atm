package service

import (
	"errors"
	"sync"
	"time"
)

var ErrRateLimitUnavailable = errors.New("rate limiter unavailable")

// SlidingWindowLimit describes one approved limit and its identity key.
type SlidingWindowLimit struct {
	Key         string
	MaxRequests int
	Window      time.Duration
}

type windowEntry struct {
	requests []time.Time
	window   time.Duration
}

// LocalSlidingWindow is suitable only for a single backend instance.
// Multi-instance deployments require an atomic shared implementation.
type LocalSlidingWindow struct {
	mu      sync.Mutex
	entries map[string]windowEntry
	maxKeys int
	lastNow time.Time
}

func NewLocalSlidingWindow(maxKeys int) (*LocalSlidingWindow, error) {
	if maxKeys <= 0 {
		return nil, errors.New("rate limiter capacity must be positive")
	}
	return &LocalSlidingWindow{entries: make(map[string]windowEntry), maxKeys: maxKeys}, nil
}

// Allow checks and records all limits atomically, or records none when denied.
// Reusing a key with a different window fails closed.
func (l *LocalSlidingWindow) Allow(now time.Time, limits []SlidingWindowLimit) (bool, error) {
	if l == nil || now.IsZero() || len(limits) == 0 {
		return false, ErrRateLimitUnavailable
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.allowLocked(now, limits)
}

// AllowNow reads the clock while holding the lock so concurrent callers do
// not appear to move time backwards solely due to scheduling.
func (l *LocalSlidingWindow) AllowNow(limits []SlidingWindowLimit) (bool, error) {
	if l == nil || len(limits) == 0 {
		return false, ErrRateLimitUnavailable
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.allowLocked(time.Now(), limits)
}

func (l *LocalSlidingWindow) allowLocked(now time.Time, limits []SlidingWindowLimit) (bool, error) {
	if !l.lastNow.IsZero() && now.Before(l.lastNow) {
		return false, ErrRateLimitUnavailable
	}
	l.lastNow = now
	for key, entry := range l.entries {
		if len(entry.requests) == 0 || !entry.requests[len(entry.requests)-1].Add(entry.window).After(now) {
			delete(l.entries, key)
		}
	}
	seen := make(map[string]bool, len(limits))
	newKeys := 0
	for _, limit := range limits {
		if limit.Key == "" || limit.MaxRequests <= 0 || limit.Window <= 0 || seen[limit.Key] {
			return false, ErrRateLimitUnavailable
		}
		seen[limit.Key] = true
		entry, exists := l.entries[limit.Key]
		if exists && entry.window != limit.Window {
			return false, ErrRateLimitUnavailable
		}
		if !exists {
			newKeys++
		}
		first := 0
		for first < len(entry.requests) && !entry.requests[first].Add(limit.Window).After(now) {
			first++
		}
		if len(entry.requests)-first >= limit.MaxRequests {
			return false, nil
		}
	}
	if len(l.entries)+newKeys > l.maxKeys {
		return false, ErrRateLimitUnavailable
	}
	for _, limit := range limits {
		entry := l.entries[limit.Key]
		first := 0
		for first < len(entry.requests) && !entry.requests[first].Add(limit.Window).After(now) {
			first++
		}
		entry.requests = append(entry.requests[first:], now)
		entry.window = limit.Window
		l.entries[limit.Key] = entry
	}
	return true, nil
}
