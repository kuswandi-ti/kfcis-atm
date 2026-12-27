package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

// AuthenticationAudit persists append-only security metadata independently of
// the operational LOG_LEVEL. Its optional JSON sink receives committed rows.
type AuthenticationAudit struct {
	db   *sql.DB
	sink domain.AuthenticationAuditSink
}

func NewAuthenticationAudit(db *sql.DB, sinks ...domain.AuthenticationAuditSink) (*AuthenticationAudit, error) {
	if db == nil || len(sinks) > 1 {
		return nil, errors.New("authentication audit requires a database handle and at most one sink")
	}
	var sink domain.AuthenticationAuditSink
	if len(sinks) == 1 {
		sink = sinks[0]
	}
	return &AuthenticationAudit{db: db, sink: sink}, nil
}

func (a *AuthenticationAudit) RecordRateLimitRejection(ctx context.Context) (resultErr error) {
	if a == nil || a.db == nil {
		return errors.New("authentication audit unavailable")
	}
	tx, err := beginAuditTx(ctx, a.db, nil, a.sink)
	if err != nil {
		return fmt.Errorf("begin rate limit audit: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	if _, err = tx.RecordAudit(ctx, auditRecord{Type: "RateLimitRejected", Outcome: "Failed", FailureCategory: "RateLimit"}); err != nil {
		return fmt.Errorf("record rate limit rejection: %w", err)
	}
	return tx.Commit()
}

// auditRecord retains account metadata only in SQL, never in the mirror type.
type auditRecord struct{ Type, NIK, DeviceID, SessionID, Outcome, FailureCategory string }

type auditTx struct {
	*sql.Tx
	ctx     context.Context
	sink    domain.AuthenticationAuditSink
	pending []domain.AuthenticationAuditEvent
}

func beginAuditTx(ctx context.Context, db *sql.DB, options *sql.TxOptions, sink domain.AuthenticationAuditSink) (*auditTx, error) {
	tx, err := db.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	return &auditTx{Tx: tx, ctx: ctx, sink: sink}, nil
}

const insertAuditSQL = `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,DeviceID,SessionID,Outcome,FailureCategory,RequestID)
OUTPUT INSERTED.AuditEventID,INSERTED.OccurredAt,INSERTED.EventType,INSERTED.Outcome,INSERTED.FailureCategory,INSERTED.RequestID
VALUES (@p1,NULLIF(@p2,''),NULLIF(@p3,''),NULLIF(@p4,''),@p5,NULLIF(@p6,''),NULLIF(@p7,''))`

func (tx *auditTx) RecordAudit(ctx context.Context, record auditRecord) (int64, error) {
	event := domain.AuthenticationAuditEvent{Type: record.Type, Outcome: record.Outcome, FailureCategory: record.FailureCategory, RequestID: domain.RequestID(ctx)}
	if !domain.ValidAuthenticationAuditLabels(event) {
		return 0, errors.New("invalid authentication audit metadata")
	}
	var category, requestID sql.NullString
	err := tx.QueryRowContext(ctx, insertAuditSQL, record.Type, record.NIK, record.DeviceID, record.SessionID, record.Outcome, record.FailureCategory, event.RequestID).
		Scan(&event.ID, &event.OccurredAt, &event.Type, &event.Outcome, &category, &requestID)
	if err != nil {
		return 0, fmt.Errorf("insert authentication audit: %w", err)
	}
	event.FailureCategory, event.RequestID = category.String, requestID.String
	event.OccurredAt = sqlUTC(event.OccurredAt)
	if !domain.ValidAuthenticationAuditMetadata(event) {
		return 0, errors.New("invalid persisted authentication audit metadata")
	}
	tx.pending = append(tx.pending, event)
	return event.ID, nil
}

func (tx *auditTx) Commit() error {
	err := tx.Tx.Commit()
	events := tx.pending
	tx.pending = nil
	if err != nil {
		return err
	}
	if tx.sink != nil {
		for _, event := range events {
			tx.sink(tx.ctx, event)
		}
	}
	return nil
}

func (tx *auditTx) Rollback() error { tx.pending = nil; return tx.Tx.Rollback() }

func optionalAuditSink(sinks []domain.AuthenticationAuditSink) domain.AuthenticationAuditSink {
	if len(sinks) == 1 {
		return sinks[0]
	}
	return nil
}

func (tx *auditTx) CollectAuditRows(ctx context.Context, query string, args ...any) error {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var event domain.AuthenticationAuditEvent
		var category, requestID sql.NullString
		if err = rows.Scan(&event.ID, &event.OccurredAt, &event.Type, &event.Outcome, &category, &requestID); err != nil {
			return errors.Join(err, rows.Close())
		}
		event.FailureCategory, event.RequestID = category.String, requestID.String
		event.OccurredAt = sqlUTC(event.OccurredAt)
		if !domain.ValidAuthenticationAuditMetadata(event) {
			return errors.Join(errors.New("invalid persisted audit metadata"), rows.Close())
		}
		tx.pending = append(tx.pending, event)
	}
	if err = rows.Err(); err != nil {
		return errors.Join(err, rows.Close())
	}
	return rows.Close()
}

// RestoreSavepoint also discards mirror events whose SQL inserts were undone.
// query is a static SQL statement supplied by repository code, never input.
func (tx *auditTx) RestoreSavepoint(ctx context.Context, query string, checkpoint int) error {
	if checkpoint < 0 || checkpoint > len(tx.pending) {
		return errors.New("invalid audit checkpoint")
	}
	if _, err := tx.Tx.ExecContext(ctx, query); err != nil {
		return err
	}
	tx.pending = tx.pending[:checkpoint]
	return nil
}

func (tx *auditTx) CommitFailure(ctx context.Context, cause error, record auditRecord) error {
	record.Outcome = "Failed"
	if _, err := tx.RecordAudit(ctx, record); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rejected authentication audit: %w", err)
	}
	return cause
}

// RollbackFailure preserves the rollback of activity/state changes on a rejected
// operation, then records only the rejection in a separate bounded transaction.
func (tx *auditTx) RollbackFailure(ctx context.Context, db *sql.DB, cause error, record auditRecord) (resultErr error) {
	if err := tx.Rollback(); err != nil {
		return fmt.Errorf("rollback rejected operation: %w", err)
	}
	rejected, err := beginAuditTx(ctx, db, nil, tx.sink)
	if err != nil {
		return fmt.Errorf("begin rejection audit: %w", err)
	}
	defer rollbackOnExit(rejected, &resultErr)
	return rejected.CommitFailure(ctx, cause, record)
}

func auditFailureCategory(err error) string {
	var failure *domain.AuthenticationAuditFailure
	if errors.As(err, &failure) && domain.ValidAuthenticationAuditCategory(failure.Category) {
		return failure.Category
	}
	switch {
	case errors.Is(err, domain.ErrActivationEmailMismatch):
		return "EmailMismatch"
	case errors.Is(err, domain.ErrActivationEmailDuplicate):
		return "DuplicateEmail"
	case errors.Is(err, domain.ErrActivationPasswordInvalid), errors.Is(err, domain.ErrInvalidCredentials):
		return "Credentials"
	default:
		return "Technical"
	}
}

// RevokeSessions observes the existing state change without adding a status or
// expiry rule. The static UPDATE includes OUTPUT for affected identity rows.
func (tx *auditTx) RevokeSessions(ctx context.Context, eventType, query string, args ...any) error {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	type target struct{ nik, device, session string }
	var targets []target
	for rows.Next() {
		var item target
		if err = rows.Scan(&item.nik, &item.device, &item.session); err != nil {
			return errors.Join(err, rows.Close())
		}
		targets = append(targets, item)
	}
	if err = rows.Err(); err != nil {
		return errors.Join(err, rows.Close())
	}
	if err = rows.Close(); err != nil {
		return err
	}
	for _, item := range targets {
		record := auditRecord{Type: eventType, NIK: item.nik, DeviceID: item.device, SessionID: item.session, Outcome: "Success"}
		if eventType == "SessionExpired" {
			record.Outcome, record.FailureCategory = "Failed", "Expired"
		}
		if _, err = tx.RecordAudit(ctx, record); err != nil {
			return err
		}
	}
	return nil
}
