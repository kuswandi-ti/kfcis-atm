package service

import (
	"context"
	"errors"
	"time"
)

type otpRetentionRepository interface {
	ExpireAndDelete(context.Context, time.Time) (int64, error)
}

// OTPRetention runs the approved retention operation on a configured schedule.
type OTPRetention struct {
	repository otpRetentionRepository
	now        func() time.Time
	timeout    time.Duration
}

func NewOTPRetention(repository otpRetentionRepository, timeout time.Duration) (*OTPRetention, error) {
	if repository == nil || timeout <= 0 {
		return nil, errors.New("OTP retention repository and positive timeout are required")
	}
	return &OTPRetention{repository: repository, now: time.Now, timeout: timeout}, nil
}

func (s *OTPRetention) RunOnce(ctx context.Context) (int64, error) {
	if s == nil || s.repository == nil || s.now == nil || ctx == nil {
		return 0, errors.New("OTP retention is unavailable")
	}
	queryCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	return s.repository.ExpireAndDelete(queryCtx, s.now().UTC())
}

// Run performs a sweep at startup and then at each configured interval.
// A maintenance error is returned to the caller for operational reporting.
func (s *OTPRetention) Run(ctx context.Context, interval time.Duration) error {
	if ctx == nil || interval <= 0 {
		return errors.New("OTP retention context and positive interval are required")
	}
	if ctx.Err() != nil {
		return nil
	}
	if _, err := s.RunOnce(ctx); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if _, err := s.RunOnce(ctx); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
		}
	}
}
