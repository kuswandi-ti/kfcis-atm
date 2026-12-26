package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type refreshStub struct {
	previous [32]byte
	next     domain.SessionTokenHashes
	err      error
}

func (s *refreshStub) RotateRefresh(_ context.Context, previous [sha256.Size]byte, next domain.SessionTokenHashes, _ time.Time) error {
	s.previous = previous
	s.next = next
	return s.err
}

func TestRefreshPersistsHashesBeforeReturningTokens(t *testing.T) {
	repo := &refreshStub{}
	svc, _ := NewSessionRefreshService(repo)
	now := time.Now()
	tokens, err := svc.Refresh(context.Background(), "old-token", now)
	if err != nil || repo.previous != security.HashOpaqueToken("old-token") || repo.next.Access != security.HashOpaqueToken(tokens.AccessToken) || repo.next.Refresh != security.HashOpaqueToken(tokens.RefreshToken) || repo.next.RefreshID == "" {
		t.Fatal("refresh did not persist hashes")
	}
	repo.err = errors.New("database failure")
	tokens, err = svc.Refresh(context.Background(), "old-token", now)
	if err == nil || tokens.AccessToken != "" || tokens.RefreshToken != "" {
		t.Fatal("tokens returned on failed persistence")
	}
}
