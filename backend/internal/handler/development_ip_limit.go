package handler

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
)

type peerLimiter interface{ Allow(string) (bool, error) }

// DevelopmentPeerRateLimit accepts direct loopback traffic only and never
// treats an untrusted forwarding header as the client address.
func DevelopmentPeerRateLimit(next http.Handler, limiter peerLimiter, audit rateLimitAudit) (http.Handler, error) {
	if next == nil || limiter == nil || audit == nil {
		return nil, errors.New("peer limit dependencies are required")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			status, value := NewServiceUnavailableError("")
			_ = WriteError(w, status, value)
			return
		}
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.IsLoopback() {
			status, value := NewServiceUnavailableError("")
			_ = WriteError(w, status, value)
			return
		}
		allowed, err := limiter.Allow(ip.Unmap().String())
		if err != nil {
			status, value := NewServiceUnavailableError("")
			_ = WriteError(w, status, value)
			return
		}
		if !allowed {
			if audit.RecordRateLimitRejection(r.Context()) != nil {
				status, value := NewServiceUnavailableError("")
				_ = WriteError(w, status, value)
				return
			}
			retryable := true
			_ = WriteError(w, http.StatusTooManyRequests, APIError{Code: "RATE_LIMIT_EXCEEDED", Message: "Terlalu banyak permintaan. Silakan coba kembali nanti.", Retryable: &retryable})
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}
