package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type scheduleStub struct {
	rows  []domain.ServiceHoursRow
	err   error
	calls int
}

func (s *scheduleStub) ReadSchedule(context.Context) ([]domain.ServiceHoursRow, error) {
	s.calls++
	return s.rows, s.err
}

func TestLoginServiceHoursReadsLatestScheduleAndFailsClosed(t *testing.T) {
	stub := &scheduleStub{}
	for day := 1; day <= 7; day++ {
		stub.rows = append(stub.rows, domain.ServiceHoursRow{Day: day, OpenSeconds: 8 * 3600, CloseSeconds: 17 * 3600})
	}
	gate, err := NewLoginServiceHours(stub)
	if err != nil {
		t.Fatal(err)
	}
	monday := time.Date(2026, 12, 28, 2, 0, 0, 0, time.UTC)
	open, err := gate.IsOpen(context.Background(), monday)
	if err != nil || !open {
		t.Fatalf("open = %v, error = %v", open, err)
	}
	stub.rows[0].OpenSeconds = 10 * 3600
	open, err = gate.IsOpen(context.Background(), monday)
	if err != nil || open || stub.calls != 2 {
		t.Fatalf("updated schedule: open = %v, error = %v, calls = %d", open, err, stub.calls)
	}
	stub.rows = stub.rows[:6]
	if open, err = gate.IsOpen(context.Background(), monday); open || !errors.Is(err, ErrServiceHoursUnknown) {
		t.Fatalf("incomplete schedule: %v, %v", open, err)
	}
	stub.err = errors.New("database failure")
	if open, err = gate.IsOpen(context.Background(), monday); open || !errors.Is(err, ErrServiceHoursUnknown) {
		t.Fatalf("database failure: %v, %v", open, err)
	}
}

func TestLoginServiceHoursRejectsInvalidSchedule(t *testing.T) {
	for _, row := range []domain.ServiceHoursRow{{Day: 1, OpenSeconds: 1, CloseSeconds: 3600}, {Day: 8, OpenSeconds: 0, CloseSeconds: 3600}, {Day: 1, OpenSeconds: 3600, CloseSeconds: 0}} {
		stub := &scheduleStub{}
		for day := 1; day <= 7; day++ {
			stub.rows = append(stub.rows, domain.ServiceHoursRow{Day: day, OpenSeconds: 0, CloseSeconds: 3600})
		}
		stub.rows[0] = row
		gate, _ := NewLoginServiceHours(stub)
		if open, err := gate.IsOpen(context.Background(), time.Now()); open || !errors.Is(err, ErrInvalidServiceHours) {
			t.Fatalf("invalid row accepted: %v, %v", open, err)
		}
	}
}
