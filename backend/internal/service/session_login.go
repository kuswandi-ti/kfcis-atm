package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

var ErrLoginServiceClosed = errors.New("service is closed")
var ErrLoginInputInvalid = errors.New("invalid login request")

type loginRepository interface {
	CreateLogin(context.Context, string, domain.NewLoginSession, time.Time, func(string, uint16) (bool, string, uint16, error)) error
}
type loginPasswordHasher interface {
	Verify([]byte, string, uint16) (bool, error)
	NeedsRehash(string, uint16) (bool, error)
	Hash([]byte) (string, uint16, error)
}
type loginHours interface {
	IsOpen(context.Context, time.Time) (bool, error)
}

type SessionLoginService struct {
	repository loginRepository
	passwords  loginPasswordHasher
	hours      loginHours
}

func NewSessionLoginService(repository loginRepository, passwords loginPasswordHasher, hours loginHours) (*SessionLoginService, error) {
	if repository == nil || passwords == nil || hours == nil {
		return nil, errors.New("login dependencies are required")
	}
	return &SessionLoginService{repository: repository, passwords: passwords, hours: hours}, nil
}

func sqlStringLength(s string) int { return len(utf16.Encode([]rune(s))) }

// Login checks the current service hours and creates a device-bound session.
func (s *SessionLoginService) Login(ctx context.Context, identity, password string, device domain.LoginDevice, now time.Time) (IssuedSessionTokens, error) {
	if s == nil || s.repository == nil || s.passwords == nil || s.hours == nil || now.IsZero() || strings.TrimSpace(identity) == "" || password == "" {
		return IssuedSessionTokens{}, ErrLoginInputInvalid
	}
	id, err := uuid.Parse(device.Identifier)
	if err != nil || id.Version() != 4 || id.Variant() != uuid.RFC4122 || strings.ToLower(device.Identifier) != id.String() || strings.TrimSpace(device.Name) == "" || sqlStringLength(device.Name) > 100 || strings.TrimSpace(device.Type) == "" || sqlStringLength(device.Type) > 50 || strings.TrimSpace(device.OperatingSystem) == "" || sqlStringLength(device.OperatingSystem) > 100 || (device.AppVersion != nil && sqlStringLength(*device.AppVersion) > 32) {
		return IssuedSessionTokens{}, ErrLoginInputInvalid
	}
	open, err := s.hours.IsOpen(ctx, now)
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	if !open {
		return IssuedSessionTokens{}, ErrLoginServiceClosed
	}
	tokens, err := issueSessionTokens(now)
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	deviceID, err := newActivationID()
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	sessionID, err := newActivationID()
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	refreshID, err := newActivationID()
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	device.Identifier = id.String()
	newSession := domain.NewLoginSession{Device: device, DeviceID: deviceID, SessionID: sessionID, Tokens: domain.SessionTokenHashes{Access: tokens.AccessHash, Refresh: tokens.RefreshHash, RefreshID: refreshID, AccessExpiresAt: tokens.AccessTokenExpiresAt, RefreshExpiresAt: tokens.RefreshTokenExpiresAt}}
	secret := []byte(password)
	defer clear(secret)
	err = s.repository.CreateLogin(ctx, identity, newSession, now.UTC(), func(hash string, version uint16) (bool, string, uint16, error) {
		matched, err := s.passwords.Verify(secret, hash, version)
		if err != nil || !matched {
			return matched, "", 0, err
		}
		needs, err := s.passwords.NeedsRehash(hash, version)
		if err != nil {
			return false, "", 0, err
		}
		if !needs {
			return true, "", 0, nil
		}
		updated, newVersion, err := s.passwords.Hash(secret)
		if err != nil {
			return false, "", 0, err
		}
		return true, updated, newVersion, nil
	})
	if err != nil {
		return IssuedSessionTokens{}, err
	}
	return tokens, nil
}
