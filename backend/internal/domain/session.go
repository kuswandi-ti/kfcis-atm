package domain

import (
	"errors"
	"time"
)

var ErrSessionInvalid = errors.New("session invalid or expired")
var ErrMemberInactive = errors.New("member inactive")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrAccountLocked = errors.New("account temporarily locked")
var ErrAccountNotActivated = errors.New("account not activated")
var ErrDeviceLimit = errors.New("active device limit reached")
var ErrDeviceNotFound = errors.New("device not found")
var ErrCannotRevokeCurrent = errors.New("use current session logout for this device")

// SessionTokenHashes contains only token digests and timestamps for storage.
type SessionTokenHashes struct {
	Access           [32]byte
	Refresh          [32]byte
	RefreshID        string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

// CurrentSession is an authenticated server-side identity and its expiry.
type CurrentSession struct {
	NIK             string
	SessionID       string
	DeviceID        string
	AccessExpiresAt time.Time
}

type LoginDevice struct {
	Identifier      string
	Name            string
	Type            string
	OperatingSystem string
	AppVersion      *string
}

type NewLoginSession struct {
	Device    LoginDevice
	DeviceID  string
	SessionID string
	Tokens    SessionTokenHashes
}

type ActiveDevice struct {
	DeviceID        string    `json:"deviceId"`
	DeviceName      string    `json:"deviceName"`
	DeviceType      string    `json:"deviceType"`
	OperatingSystem string    `json:"operatingSystem"`
	AppVersion      *string   `json:"appVersion"`
	LastActiveAt    time.Time `json:"lastActiveAt"`
	IsCurrent       bool      `json:"isCurrent"`
}
