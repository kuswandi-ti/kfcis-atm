package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type otpIssueStub struct {
	state  domain.ActivationIssueState
	issued domain.ActivationIssue
	saved  bool
}

func (s *otpIssueStub) IssueOTP(_ context.Context, _ string, _ [sha256.Size]byte, _ time.Time, send func(domain.ActivationIssueState) (domain.ActivationIssue, error)) error {
	v, err := send(s.state)
	if err != nil {
		return err
	}
	s.issued = v
	s.saved = true
	return nil
}

type otpPasswordStub struct{ valid bool }

func (s otpPasswordStub) Verify(_ []byte, _ string, _ uint16) (bool, error) { return s.valid, nil }

type otpSenderStub struct {
	otp   string
	calls int
	err   error
}

func (s *otpSenderStub) SendActivationOTP(_ context.Context, _ string, otp, _ string) error {
	s.calls++
	s.otp = otp
	return s.err
}

func TestActivationOTPIssuanceAndResend(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	id := "623e4567-e89b-42d3-a456-426614174000"
	hasher, _ := security.NewActivationOTPHasher(1, map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)})
	repo := &otpIssueStub{state: domain.ActivationIssueState{Status: "Ready", Email: "synthetic@example.invalid", PasswordHash: "hash", PasswordPepperVersion: 1}}
	sender := &otpSenderStub{}
	svc, _ := NewActivationOTPIssuer(repo, otpPasswordStub{true}, hasher, sender)
	svc.now = func() time.Time { return now }
	if err := svc.Issue(context.Background(), id, "credential", "synthetic@example.invalid", "temporary", false); err != nil || !repo.saved || repo.issued.ResendCount != 0 {
		t.Fatal("initial OTP issuance failed")
	}
	match, err := hasher.Verify(repo.issued.KeyVersion, id, sender.otp, repo.issued.Hash)
	if err != nil || !match {
		t.Fatal("stored digest does not match sent OTP")
	}
	repo.saved = false
	repo.state.Status = "InProgress"
	last := now
	repo.state.LastSentAt = &last
	if err = svc.Issue(context.Background(), id, "credential", "", "", true); !errors.Is(err, ErrOTPResendLimited) || repo.saved {
		t.Fatal("resend cooldown not enforced")
	}
	now = now.Add(time.Minute)
	repo.state.ResendCount = 4
	if err = svc.Issue(context.Background(), id, "credential", "", "", true); err != nil || repo.issued.ResendCount != 5 || repo.issued.ResendLockedUntil == nil || !repo.issued.ResendLockedUntil.Equal(now.Add(24*time.Hour)) {
		t.Fatal("fifth resend did not lock")
	}
	lockedUntil := *repo.issued.ResendLockedUntil
	repo.state.ResendCount = repo.issued.ResendCount
	repo.state.ResendLockedUntil = &lockedUntil
	lastResendAt := now
	repo.state.LastSentAt = &lastResendAt
	now = lockedUntil.Add(-time.Nanosecond)
	if err = svc.Issue(context.Background(), id, "credential", "", "", true); !errors.Is(err, ErrOTPResendLimited) {
		t.Fatal("resend accepted before 24-hour lock expired")
	}
	now = lockedUntil
	if err = svc.Issue(context.Background(), id, "credential", "", "", true); err != nil || repo.issued.ResendCount != 1 || repo.issued.ResendLockedUntil != nil {
		t.Fatal("resend quota did not reset when 24-hour lock expired")
	}
	repo.saved = false
	sender.err = errors.New("provider failure")
	if err = svc.Issue(context.Background(), id, "credential", "", "", true); err == nil || repo.saved {
		t.Fatal("failed send changed OTP state")
	}
}

func TestActivationOTPRejectsWrongEmailAndPassword(t *testing.T) {
	hasher, _ := security.NewActivationOTPHasher(1, map[uint16][]byte{1: bytes.Repeat([]byte{1}, 32)})
	repo := &otpIssueStub{state: domain.ActivationIssueState{Status: "Ready", Email: "synthetic@example.invalid"}}
	sender := &otpSenderStub{}
	svc, _ := NewActivationOTPIssuer(repo, otpPasswordStub{false}, hasher, sender)
	for _, item := range []struct {
		email string
		want  error
	}{{"other@example.invalid", domain.ErrActivationEmailMismatch}, {"synthetic@example.invalid", domain.ErrActivationPasswordInvalid}} {
		if err := svc.Issue(context.Background(), "id", "credential", item.email, "wrong", false); !errors.Is(err, item.want) {
			t.Fatal("invalid credentials accepted")
		}
	}
	if sender.calls != 0 {
		t.Fatal("OTP sent for invalid credentials")
	}
}
