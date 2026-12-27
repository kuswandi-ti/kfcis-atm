package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/service"
)

type endpointRateLimiter interface {
	AllowNow([]service.SlidingWindowLimit) (bool, error)
}

// ActivationEmailLimit applies RL-03 to the activation process identifier.
func ActivationEmailLimit(r *http.Request) ([]service.SlidingWindowLimit, error) {
	if r == nil {
		return nil, errors.New("request unavailable")
	}
	id := strings.ToLower(r.PathValue("activationId"))
	parsed, err := uuid.Parse(id)
	if err != nil || parsed.Version() != 4 || parsed.Variant() != uuid.RFC4122 {
		id = "invalid"
	} else {
		id = parsed.String()
	}
	sum := sha256.Sum256([]byte(id))
	return []service.SlidingWindowLimit{{Key: "activation-email:" + hex.EncodeToString(sum[:]), MaxRequests: 5, Window: 15 * time.Minute}}, nil
}

type rateSessionResolver interface {
	RateLimitSessionID(context.Context, [sha256.Size]byte, bool) (string, error)
}

// SessionLimit resolves a session from its token before applying RL-09 or RL-10.
func SessionLimit(resolver rateSessionResolver, refresh bool) (endpointLimitSelector, error) {
	if resolver == nil {
		return nil, errors.New("session rate limit resolver is required")
	}
	return func(r *http.Request) ([]service.SlidingWindowLimit, error) {
		var token string
		if refresh {
			if r.Body == nil {
				return nil, errors.New("refresh request unavailable")
			}
			data, err := io.ReadAll(io.LimitReader(r.Body, 65537))
			if err != nil {
				return nil, errors.New("refresh request unavailable")
			}
			if len(data) > 65536 {
				return nil, ErrInvalidJSONRequest
			}
			r.Body = io.NopCloser(bytes.NewReader(data))
			var body struct {
				Token string `json:"refreshToken"`
			}
			if json.Unmarshal(data, &body) == nil {
				token = body.Token
			}
		} else {
			token, _ = authToken(r, "Bearer")
		}
		id := "unknown"
		if token != "" {
			resolved, err := resolver.RateLimitSessionID(r.Context(), security.HashOpaqueToken(token), refresh)
			if err != nil {
				return nil, err
			}
			if resolved != "" {
				id = resolved
			}
		}
		prefix := "session:"
		if refresh {
			prefix = "refresh:"
		}
		return []service.SlidingWindowLimit{{Key: prefix + id, MaxRequests: 30, Window: 15 * time.Minute}}, nil
	}, nil
}

// PasswordResetRequestLimit applies RL-06 using the direct peer and an email digest.
func PasswordResetRequestLimit(r *http.Request) ([]service.SlidingWindowLimit, error) {
	if r == nil || r.Body == nil {
		return nil, ErrInvalidJSONRequest
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, 65537))
	if err != nil || len(data) > 65536 {
		return nil, ErrInvalidJSONRequest
	}
	r.Body = io.NopCloser(bytes.NewReader(data))
	var body struct {
		Email string `json:"email"`
	}
	if json.Unmarshal(data, &body) != nil || strings.TrimSpace(body.Email) == "" {
		return nil, ErrInvalidJSONRequest
	}
	ip, err := directPeerKey(r)
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(body.Email))))
	return []service.SlidingWindowLimit{
		{Key: "password-reset-ip:" + ip, MaxRequests: 5, Window: 15 * time.Minute},
		{Key: "password-reset-email:" + hex.EncodeToString(digest[:]), MaxRequests: 5, Window: 15 * time.Minute},
	}, nil
}

// PasswordResetTokenLimit applies RL-07 to the direct peer and reset-token digest.
func PasswordResetTokenLimit(r *http.Request) ([]service.SlidingWindowLimit, error) {
	return passwordResetTokenLimit(r, "password-reset-validate")
}

// PasswordResetCompleteLimit applies RL-08 to the direct peer and reset-token digest.
func PasswordResetCompleteLimit(r *http.Request) ([]service.SlidingWindowLimit, error) {
	return passwordResetTokenLimit(r, "password-reset-complete")
}

func passwordResetTokenLimit(r *http.Request, prefix string) ([]service.SlidingWindowLimit, error) {
	if r == nil {
		return nil, errors.New("request unavailable")
	}
	ip, err := directPeerKey(r)
	if err != nil {
		return nil, err
	}
	token, ok := authToken(r, "PasswordReset")
	if !ok {
		token = "invalid"
	}
	digest := security.HashOpaqueToken(token)
	return []service.SlidingWindowLimit{
		{Key: prefix + "-ip:" + ip, MaxRequests: 5, Window: 15 * time.Minute},
		{Key: prefix + "-token:" + hex.EncodeToString(digest[:]), MaxRequests: 5, Window: 15 * time.Minute},
	}, nil
}

func directPeerKey(r *http.Request) (string, error) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "", errors.New("peer address unavailable")
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return "", errors.New("peer address unavailable")
	}
	return ip.Unmap().String(), nil
}

type endpointLimitSelector func(*http.Request) ([]service.SlidingWindowLimit, error)

// EndpointRateLimit applies a selected endpoint limit and audits rejection.
func EndpointRateLimit(next http.Handler, limiter endpointRateLimiter, audit rateLimitAudit, selectLimits endpointLimitSelector) (http.Handler, error) {
	if next == nil || limiter == nil || audit == nil || selectLimits == nil {
		return nil, errors.New("endpoint rate limit dependencies are required")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limits, err := selectLimits(r)
		if err != nil {
			if errors.Is(err, ErrInvalidJSONRequest) {
				requestError(w)
				return
			}
			status, apiError := NewServiceUnavailableError("")
			_ = WriteError(w, status, apiError)
			return
		}
		allowed, err := limiter.AllowNow(limits)
		if err != nil {
			status, apiError := NewServiceUnavailableError("")
			_ = WriteError(w, status, apiError)
			return
		}
		if !allowed {
			if err = audit.RecordRateLimitRejection(r.Context()); err != nil {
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

// DevelopmentStartActivationLimit reads the direct peer address only. It does
// not trust forwarding headers; a trusted proxy policy is required elsewhere.
func DevelopmentStartActivationLimit(r *http.Request) ([]service.SlidingWindowLimit, error) {
	if r == nil {
		return nil, errors.New("request unavailable")
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return nil, errors.New("peer address unavailable")
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsLoopback() {
		return nil, errors.New("development peer is not loopback")
	}
	return []service.SlidingWindowLimit{{Key: "start-activation:" + ip.Unmap().String(), MaxRequests: 5, Window: 15 * time.Minute}}, nil
}
