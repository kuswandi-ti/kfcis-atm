package service

import (
	"errors"
	"time"
	_ "time/tzdata"
)

var (
	ErrServiceHoursUnknown = errors.New("current service hours are unavailable")
	ErrInvalidServiceHours = errors.New("service hours configuration is invalid")
)

// DailyServiceWindow contains configured minutes after midnight for one weekday.
type DailyServiceWindow struct {
	StartMinute int
	EndMinute   int
}

// EvaluateServiceHours determines availability using the backend WIB clock.
// The opening minute is inclusive; the configured closing minute is closed.
func EvaluateServiceHours(now time.Time, schedule map[time.Weekday]DailyServiceWindow, latestConfigurationAvailable bool) (bool, error) {
	if !latestConfigurationAvailable {
		return false, ErrServiceHoursUnknown
	}
	window, ok := schedule[now.In(jakartaLocation()).Weekday()]
	if !ok {
		return false, ErrServiceHoursUnknown
	}
	if window.StartMinute < 0 || window.StartMinute >= 24*60 || window.EndMinute < 0 || window.EndMinute >= 24*60 || window.StartMinute >= window.EndMinute {
		return false, ErrInvalidServiceHours
	}
	local := now.In(jakartaLocation())
	minute := local.Hour()*60 + local.Minute()
	return minute >= window.StartMinute && minute < window.EndMinute, nil
}

func jakartaLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		// The embedded time zone database makes this fallback unreachable in a valid Go runtime.
		return time.FixedZone("WIB", 7*60*60)
	}
	return location
}
