package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type loginRepositoryStub struct {
	session domain.NewLoginSession
	err     error
	calls   int
}

func (s *loginRepositoryStub) CreateLogin(_ context.Context, _ string, session domain.NewLoginSession, _ time.Time, verify func(string, uint16) (bool, string, uint16, error)) error {
	s.calls++
	matched, _, _, err := verify("hash", 1)
	if err != nil {
		return err
	}
	if !matched {
		return domain.ErrInvalidCredentials
	}
	s.session = session
	return s.err
}

type loginHasherStub struct{ matched bool }

func (s loginHasherStub) Verify([]byte, string, uint16) (bool, error) { return s.matched, nil }
func (s loginHasherStub) NeedsRehash(string, uint16) (bool, error)    { return false, nil }
func (s loginHasherStub) Hash([]byte) (string, uint16, error)         { return "", 0, nil }

type loginHoursStub struct {
	open bool
	err  error
}

func (s loginHoursStub) IsOpen(context.Context, time.Time) (bool, error) { return s.open, s.err }

func TestLoginChecksHoursAndPersistsOnlyDigests(t *testing.T) {
	repo := &loginRepositoryStub{}
	device := domain.LoginDevice{Identifier: "623e4567-e89b-42d3-a456-426614174000", Name: "synthetic", Type: "android", OperatingSystem: "android"}
	svc, _ := NewSessionLoginService(repo, loginHasherStub{true}, loginHoursStub{open: true})
	tokens, err := svc.Login(context.Background(), "synthetic", "password", device, time.Now())
	if err != nil || repo.calls != 1 || repo.session.Tokens.Access != security.HashOpaqueToken(tokens.AccessToken) || repo.session.Tokens.Refresh != security.HashOpaqueToken(tokens.RefreshToken) {
		t.Fatal("successful login did not persist token digests")
	}
	repo.err = errors.New("storage failure")
	if result, err := svc.Login(context.Background(), "synthetic", "password", device, time.Now()); err == nil || result.AccessToken != "" {
		t.Fatal("login exposed tokens on failure")
	}
	repo.calls = 0
	svc, _ = NewSessionLoginService(repo, loginHasherStub{true}, loginHoursStub{})
	if _, err := svc.Login(context.Background(), "synthetic", "password", device, time.Now()); !errors.Is(err, ErrLoginServiceClosed) || repo.calls != 0 {
		t.Fatal("closed service did not prevent login")
	}
	device.Identifier = "not-uuid"
	if _, err := svc.Login(context.Background(), "synthetic", "password", device, time.Now()); !errors.Is(err, ErrLoginInputInvalid) {
		t.Fatal("invalid device identifier accepted")
	}
}
