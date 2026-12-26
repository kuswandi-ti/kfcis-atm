package service

import (
	"errors"
	"sync"
	"time"
)

const developmentGlobalTokenInterval = time.Second / 5
const developmentGlobalBurst = 20

// DevelopmentGlobalLimit implements the Owner-approved single-instance limit.
type DevelopmentGlobalLimit struct {
	mu     sync.Mutex
	credit time.Duration
	last   time.Time
	now    func() time.Time
}

// NewDevelopmentGlobalLimit refuses use in other environments.
func NewDevelopmentGlobalLimit(environment string) (*DevelopmentGlobalLimit, error) {
	if environment != "development" {
		return nil, errors.New("local global limit is approved only for development")
	}
	return &DevelopmentGlobalLimit{credit: developmentGlobalBurst * developmentGlobalTokenInterval, now: time.Now}, nil
}

// Allow grants a request if one token is available. A backward clock fails closed.
func (l *DevelopmentGlobalLimit) Allow() (bool, error) {
	if l == nil {
		return false, ErrRateLimitUnavailable
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.now == nil {
		return false, ErrRateLimitUnavailable
	}
	now := l.now()
	if now.IsZero() {
		return false, ErrRateLimitUnavailable
	}
	if !l.last.IsZero() {
		elapsed := now.Sub(l.last)
		if elapsed < 0 {
			return false, ErrRateLimitUnavailable
		}
		capacity := developmentGlobalBurst * developmentGlobalTokenInterval
		if elapsed >= capacity-l.credit {
			l.credit = capacity
		} else {
			l.credit += elapsed
		}
	}
	l.last = now
	if l.credit < developmentGlobalTokenInterval {
		return false, nil
	}
	l.credit -= developmentGlobalTokenInterval
	return true, nil
}
