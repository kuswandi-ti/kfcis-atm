package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

// OTPRetentionRepository maintains only internal OTP and audit records.
type OTPRetentionRepository struct {
	db   *sql.DB
	sink domain.AuthenticationAuditSink
}

func NewOTPRetentionRepository(db *sql.DB, sinks ...domain.AuthenticationAuditSink) (*OTPRetentionRepository, error) {
	if db == nil || len(sinks) > 1 {
		return nil, errors.New("OTP retention requires a database handle")
	}
	return &OTPRetentionRepository{db: db, sink: optionalAuditSink(sinks)}, nil
}

// ExpireAndDelete marks expired active OTPs terminal and deletes only terminal
// records older than 90 days. The operation and expiry audit are atomic.
func (r *OTPRetentionRepository) ExpireAndDelete(ctx context.Context, now time.Time) (_ int64, resultErr error) {
	if r == nil || r.db == nil || now.IsZero() {
		return 0, errors.New("OTP retention is unavailable")
	}
	tx, err := beginAuditTx(ctx, r.db, &sql.TxOptions{Isolation: sql.LevelSerializable}, r.sink)
	if err != nil {
		return 0, fmt.Errorf("begin OTP retention: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	err = tx.CollectAuditRows(ctx, `DECLARE @Expired TABLE (ActivationID uniqueidentifier NOT NULL);
UPDATE dbo.tbl_account_otp SET Status='Expired', TerminalAt=@p1
OUTPUT INSERTED.ActivationID INTO @Expired(ActivationID)
WHERE Status='Active' AND OTPExpiresAt<=@p1;
INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID)
OUTPUT INSERTED.AuditEventID,INSERTED.OccurredAt,INSERTED.EventType,INSERTED.Outcome,INSERTED.FailureCategory,INSERTED.RequestID
SELECT 'OTPExpired',a.NIK,'Failed','Expired',NULLIF(@p2,'') FROM @Expired e
JOIN dbo.tbl_account_activation a ON a.ActivationID=e.ActivationID;`, now.UTC(), domain.RequestID(ctx))
	if err != nil {
		return 0, fmt.Errorf("expire OTP records: %w", err)
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM dbo.tbl_account_otp
WHERE Status IN ('Verified','Expired','Invalidated','Locked') AND TerminalAt IS NOT NULL AND TerminalAt < @p1`, now.UTC().Add(-90*24*time.Hour))
	if err != nil {
		return 0, fmt.Errorf("delete retained OTP history: %w", err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("count deleted OTP history: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit OTP retention: %w", err)
	}
	return deleted, nil
}
