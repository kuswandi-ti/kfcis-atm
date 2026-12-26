package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type otpVerifyStub struct {
	state          domain.ActivationOTPState
	decision       domain.ActivationOTPDecision
	credentialHash [32]byte
	err            error
}

type lockedOTPStub struct {
	mu     sync.Mutex
	state  domain.ActivationOTPState
	status string
}

func (s *lockedOTPStub) VerifyOTP(_ context.Context, _ string, _ [sha256.Size]byte, _ time.Time, decide func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error)) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != "Active" {
		return false, nil
	}
	decision, err := decide(s.state)
	if err != nil {
		return false, err
	}
	s.state.FailedAttempts = decision.FailedAttempts
	s.status = decision.Status
	return decision.Status == "Verified", nil
}

func TestOTPConcurrentAttemptsCannotBypassThirdFailure(t *testing.T) {
	h, _ := security.NewActivationOTPHasher(1, map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)})
	id := "623e4567-e89b-42d3-a456-426614174000"
	hash, version, err := h.Digest(id, "001234")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	repo := &lockedOTPStub{state: domain.ActivationOTPState{Hash: hash, KeyVersion: version, ExpiresAt: now.Add(time.Minute)}, status: "Active"}
	svc, _ := NewActivationOTPVerifier(repo, h)
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := svc.Verify(context.Background(), id, "credential", "001235", now); err == nil {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 0 || repo.status != "Locked" || repo.state.FailedAttempts != 3 {
		t.Fatalf("wrong OTP attempts bypassed lock: accepted=%d status=%s attempts=%d", accepted.Load(), repo.status, repo.state.FailedAttempts)
	}
	if err := svc.Verify(context.Background(), id, "credential", "001234", now); !errors.Is(err, ErrOTPInvalid) {
		t.Fatal("locked OTP accepted")
	}
}

func TestOTPConcurrentValidVerificationSucceedsOnce(t *testing.T) {
	h, err := security.NewActivationOTPHasher(1, map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	const activationID = "623e4567-e89b-42d3-a456-426614174000"
	const otp = "001234"
	hash, version, err := h.Digest(activationID, otp)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	repo := &lockedOTPStub{state: domain.ActivationOTPState{Hash: hash, KeyVersion: version, ExpiresAt: now.Add(time.Minute)}, status: "Active"}
	svc, err := NewActivationOTPVerifier(repo, h)
	if err != nil {
		t.Fatal(err)
	}
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := svc.Verify(context.Background(), activationID, "credential", otp, now); err == nil {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 1 || repo.status != "Verified" {
		t.Fatalf("valid OTP was accepted %d times with status %s; want once and Verified", accepted.Load(), repo.status)
	}
}

func (s *otpVerifyStub) VerifyOTP(_ context.Context, _ string, credential [sha256.Size]byte, _ time.Time, decide func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error)) (bool, error) {
	s.credentialHash = credential
	if s.err != nil {
		return false, s.err
	}
	d, err := decide(s.state)
	s.decision = d
	return d.Status == "Verified", err
}

func TestOTPVerificationTransitions(t *testing.T) {
	h, _ := security.NewActivationOTPHasher(1, map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)})
	id := "623e4567-e89b-42d3-a456-426614174000"
	hash, version, err := h.Digest(id, "001234")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 26, 4, 0, 0, 0, time.UTC)
	stub := &otpVerifyStub{state: domain.ActivationOTPState{Hash: hash, KeyVersion: version, ExpiresAt: now.Add(time.Minute)}}
	svc, _ := NewActivationOTPVerifier(stub, h)
	if err = svc.Verify(context.Background(), id, "credential", "001234", now); err != nil || stub.decision.Status != "Verified" || stub.decision.VerifiedAt == nil || stub.credentialHash != security.HashOpaqueToken("credential") {
		t.Fatal("valid OTP not verified")
	}
	stub.state.FailedAttempts = 2
	if err = svc.Verify(context.Background(), id, "credential", "001235", now); !errors.Is(err, ErrOTPInvalid) || stub.decision.Status != "Locked" || stub.decision.FailedAttempts != 3 {
		t.Fatal("third failure did not lock OTP")
	}
	stub.state.FailedAttempts = 0
	stub.state.ExpiresAt = now
	if err = svc.Verify(context.Background(), id, "credential", "001234", now); !errors.Is(err, ErrOTPInvalid) || stub.decision.Status != "Expired" {
		t.Fatal("expired OTP accepted")
	}
	stub.err = errors.New("database failure")
	if err = svc.Verify(context.Background(), id, "credential", "001234", now); err == nil || errors.Is(err, ErrOTPInvalid) {
		t.Fatal("database failure was hidden")
	}
}

func TestOTPExpiryBoundary(t *testing.T) {
	h, err := security.NewActivationOTPHasher(1, map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	const activationID = "623e4567-e89b-42d3-a456-426614174000"
	const otp = "001234"
	hash, version, err := h.Digest(activationID, otp)
	if err != nil {
		t.Fatal(err)
	}
	expiresAt := time.Date(2026, 12, 26, 4, 5, 0, 0, time.UTC)

	for _, tc := range []struct {
		name       string
		now        time.Time
		wantStatus string
		wantErr    bool
	}{
		{name: "just before expiry", now: expiresAt.Add(-time.Nanosecond), wantStatus: "Verified"},
		{name: "at expiry", now: expiresAt, wantStatus: "Expired", wantErr: true},
		{name: "after expiry", now: expiresAt.Add(time.Nanosecond), wantStatus: "Expired", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &otpVerifyStub{state: domain.ActivationOTPState{Hash: hash, KeyVersion: version, ExpiresAt: expiresAt}}
			svc, err := NewActivationOTPVerifier(stub, h)
			if err != nil {
				t.Fatal(err)
			}
			err = svc.Verify(context.Background(), activationID, "credential", otp, tc.now)
			if (err != nil) != tc.wantErr || stub.decision.Status != tc.wantStatus {
				t.Fatalf("Verify() error=%v status=%q; want error=%v status=%q", err, stub.decision.Status, tc.wantErr, tc.wantStatus)
			}
		})
	}
}
