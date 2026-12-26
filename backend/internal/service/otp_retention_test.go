package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type retentionStub struct {
	calls atomic.Int32
	err   error
}

func (s *retentionStub) ExpireAndDelete(context.Context, time.Time) (int64, error) {
	s.calls.Add(1)
	return 3, s.err
}

func TestOTPRetentionRunOnceAndFailure(t *testing.T) {
	repo := &retentionStub{}
	svc, err := NewOTPRetention(repo, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if count, err := svc.RunOnce(context.Background()); err != nil || count != 3 || repo.calls.Load() != 1 {
		t.Fatal("retention sweep failed")
	}
	repo.err = errors.New("database error")
	if err := svc.Run(context.Background(), time.Hour); err == nil {
		t.Fatal("scheduler hid database failure")
	}
	if err := svc.Run(context.Background(), 0); err == nil {
		t.Fatal("invalid interval accepted")
	}
}

func TestOTPRetentionStopsOnCancellation(t *testing.T) {
	repo := &retentionStub{}
	svc, _ := NewOTPRetention(repo, time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := svc.Run(ctx, time.Hour); err != nil {
		t.Fatal(err)
	}
}

func TestOTPRetentionRunsOnSchedule(t *testing.T) {
	repo := &retentionStub{}
	svc, err := NewOTPRetention(repo, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx, time.Millisecond) }()
	deadline := time.After(time.Second)
	for repo.calls.Load() < 2 {
		select {
		case <-deadline:
			cancel()
			if err := <-done; err != nil {
				t.Errorf("scheduler shutdown: %v", err)
			}
			t.Fatal("scheduled sweep did not run")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
