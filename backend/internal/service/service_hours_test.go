package service

import (
	"errors"
	"testing"
	"time"
)

func TestEvaluateServiceHoursUsesWIBAndClosingBoundary(t *testing.T) {
	schedule := map[time.Weekday]DailyServiceWindow{
		time.Monday: {StartMinute: 8 * 60, EndMinute: 17 * 60},
	}
	tests := []struct {
		name string
		now  time.Time
		want bool
	}{
		{name: "before opening", now: time.Date(2026, 12, 21, 0, 59, 0, 0, time.UTC), want: false},
		{name: "opening inclusive", now: time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC), want: true},
		{name: "during service", now: time.Date(2026, 12, 21, 8, 30, 0, 0, time.UTC), want: true},
		{name: "closing boundary is closed", now: time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC), want: false},
		{name: "after closing", now: time.Date(2026, 12, 21, 10, 1, 0, 0, time.UTC), want: false},
		{name: "weekday uses Jakarta", now: time.Date(2026, 12, 20, 23, 30, 0, 0, time.UTC), want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := EvaluateServiceHours(test.now, schedule, true)
			if err != nil || got != test.want {
				t.Fatalf("EvaluateServiceHours() = %v, %v, want %v, nil", got, err, test.want)
			}
		})
	}
}

func TestEvaluateServiceHoursFailsClosedWhenConfigurationIsUnknown(t *testing.T) {
	open, err := EvaluateServiceHours(time.Now(), nil, false)
	if open || !errors.Is(err, ErrServiceHoursUnknown) {
		t.Fatalf("EvaluateServiceHours() = %v, %v, want closed and unknown", open, err)
	}

	open, err = EvaluateServiceHours(time.Now(), map[time.Weekday]DailyServiceWindow{}, true)
	if open || !errors.Is(err, ErrServiceHoursUnknown) {
		t.Fatalf("missing-day EvaluateServiceHours() = %v, %v, want closed and unknown", open, err)
	}
}

func TestEvaluateServiceHoursRejectsInvalidWindow(t *testing.T) {
	now := time.Date(2026, 12, 21, 2, 0, 0, 0, time.UTC)
	open, err := EvaluateServiceHours(now, map[time.Weekday]DailyServiceWindow{
		time.Monday: {StartMinute: 17 * 60, EndMinute: 8 * 60},
	}, true)
	if open || !errors.Is(err, ErrInvalidServiceHours) {
		t.Fatalf("invalid-window EvaluateServiceHours() = %v, %v", open, err)
	}
}
