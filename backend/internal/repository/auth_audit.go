package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

// AuthenticationAudit writes security events to the append-only audit table.
type AuthenticationAudit struct{ db *sql.DB }

func NewAuthenticationAudit(db *sql.DB) (*AuthenticationAudit, error) {
	if db == nil {
		return nil, errors.New("authentication audit requires a database handle")
	}
	return &AuthenticationAudit{db: db}, nil
}

// RecordRateLimitRejection stores metadata without credentials or request data.
func (a *AuthenticationAudit) RecordRateLimitRejection(ctx context.Context) error {
	if a == nil || a.db == nil {
		return errors.New("authentication audit unavailable")
	}
	_, err := a.db.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType, Outcome, FailureCategory,RequestID) VALUES (@p1, @p2, @p3,NULLIF(@p4,''))`, "RateLimitRejected", "Failed", "RateLimit", domain.RequestID(ctx))
	if err != nil {
		return fmt.Errorf("record rate limit rejection: %w", err)
	}
	return nil
}
