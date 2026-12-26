package handler

import (
	"context"
	"errors"
	"net/http"
)

type globalRateLimiter interface{ Allow() (bool, error) }
type rateLimitAudit interface{ RecordRateLimitRejection(context.Context) error }

// GlobalRateLimit applies a global limit and requires auditable rejections.
func GlobalRateLimit(next http.Handler, limiter globalRateLimiter, audit rateLimitAudit) (http.Handler, error) {
	if next == nil || limiter == nil || audit == nil {
		return nil, errors.New("global rate limit dependencies are required")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed, err := limiter.Allow()
		if err != nil {
			status, apiError := NewServiceUnavailableError("")
			_ = WriteError(w, status, apiError)
			return
		}
		if !allowed {
			if err := audit.RecordRateLimitRejection(r.Context()); err != nil {
				status, apiError := NewServiceUnavailableError("")
				_ = WriteError(w, status, apiError)
				return
			}
			retryable := true
			_ = WriteError(w, http.StatusTooManyRequests, APIError{Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak permintaan. Silakan coba kembali nanti.", Retryable: &retryable})
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}
