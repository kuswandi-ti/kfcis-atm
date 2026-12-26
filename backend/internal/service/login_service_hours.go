package service

import (
	"context"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type serviceHoursReader interface {
	ReadSchedule(context.Context) ([]domain.ServiceHoursRow, error)
}

// LoginServiceHours checks the latest schedule for each login attempt.
type LoginServiceHours struct{ reader serviceHoursReader }

func NewLoginServiceHours(reader serviceHoursReader) (*LoginServiceHours, error) {
	if reader == nil {
		return nil, ErrServiceHoursUnknown
	}
	return &LoginServiceHours{reader: reader}, nil
}

// IsOpen rejects incomplete or invalid schedules and propagates no raw database error.
func (s *LoginServiceHours) IsOpen(ctx context.Context, now time.Time) (bool, error) {
	if s == nil || s.reader == nil || now.IsZero() {
		return false, ErrServiceHoursUnknown
	}
	rows, err := s.reader.ReadSchedule(ctx)
	if err != nil {
		return false, ErrServiceHoursUnknown
	}
	if len(rows) != 7 {
		return false, ErrServiceHoursUnknown
	}
	schedule := make(map[time.Weekday]DailyServiceWindow, 7)
	for _, row := range rows {
		if row.Day < 1 || row.Day > 7 || row.OpenSeconds < 0 || row.CloseSeconds >= 24*3600 || row.OpenSeconds >= row.CloseSeconds || row.OpenSeconds%60 != 0 || row.CloseSeconds%60 != 0 {
			return false, ErrInvalidServiceHours
		}
		day := time.Weekday(row.Day % 7)
		if _, exists := schedule[day]; exists {
			return false, ErrInvalidServiceHours
		}
		schedule[day] = DailyServiceWindow{StartMinute: row.OpenSeconds / 60, EndMinute: row.CloseSeconds / 60}
	}
	return EvaluateServiceHours(now, schedule, true)
}
