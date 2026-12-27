package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

var ErrActivationNotPrepared = domain.ErrActivationNotPrepared
var ErrAlreadyActivated = domain.ErrAlreadyActivated
var ErrActivationCredentialInvalid = domain.ErrActivationCredentialInvalid
var ErrActivationPrerequisite = domain.ErrActivationPrerequisite
var ErrActivationEmailDuplicate = domain.ErrActivationEmailDuplicate
var ErrActivationPasswordInvalid = domain.ErrActivationPasswordInvalid

// ActivationRepository persists activation process state in SQL Server.
type ActivationRepository struct {
	db   *sql.DB
	sink domain.AuthenticationAuditSink
}

func NewActivationRepository(db *sql.DB, sinks ...domain.AuthenticationAuditSink) (*ActivationRepository, error) {
	if db == nil || len(sinks) > 1 {
		return nil, errors.New("activation repository requires a database handle")
	}
	return &ActivationRepository{db: db, sink: optionalAuditSink(sinks)}, nil
}

// Status returns a process state only when its activation credential is valid.
func (r *ActivationRepository) Status(ctx context.Context, activationID string, credentialHash [sha256.Size]byte, now time.Time) (string, error) {
	if r == nil || r.db == nil || activationID == "" || now.IsZero() {
		return "", ErrActivationCredentialInvalid
	}
	var status string
	err := r.db.QueryRowContext(ctx, `SELECT Status FROM dbo.tbl_account_activation WHERE ActivationID = @p1 AND ActivationCredentialHash = @p2 AND CredentialExpiresAt > @p3`, activationID, credentialHash[:], now.UTC()).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrActivationCredentialInvalid
	}
	if err != nil {
		return "", fmt.Errorf("read activation status: %w", err)
	}
	if status != "Ready" && status != "InProgress" && status != "Activated" {
		return "", errors.New("invalid stored activation status")
	}
	return status, nil
}

// IssueOTP locks one activation through delivery so concurrent resends cannot
// replace an OTP or consume quota until the sender reports success.
func (r *ActivationRepository) IssueOTP(ctx context.Context, activationID string, credentialHash [sha256.Size]byte, now time.Time, send func(domain.ActivationIssueState) (domain.ActivationIssue, error)) (resultErr error) {
	if r == nil || r.db == nil || activationID == "" || now.IsZero() || send == nil {
		return errors.New("invalid OTP issuance arguments")
	}
	tx, err := beginAuditTx(ctx, r.db, &sql.TxOptions{Isolation: sql.LevelSerializable}, r.sink)
	if err != nil {
		return fmt.Errorf("begin OTP issuance: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var state domain.ActivationIssueState
	var nik string
	var hash sql.NullString
	var version sql.NullInt16
	var lastSent, lockedUntil sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT a.NIK, a.Email, a.PasswordHash, a.PasswordPepperVersion, p.Status, p.LastSentAt, p.ResendCount, p.ResendLockedUntil
FROM dbo.tbl_account_activation p WITH (UPDLOCK, HOLDLOCK)
JOIN dbo.tbl_account a WITH (UPDLOCK, HOLDLOCK) ON a.NIK = p.NIK
WHERE p.ActivationID = @p1 AND p.ActivationCredentialHash = @p2 AND p.CredentialExpiresAt > @p3 AND p.Status IN ('Ready','InProgress')`, activationID, credentialHash[:], now.UTC()).Scan(&nik, &state.Email, &hash, &version, &state.Status, &lastSent, &state.ResendCount, &lockedUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return tx.CommitFailure(ctx, ErrActivationCredentialInvalid, auditRecord{Type: "OTPIssued", FailureCategory: "InvalidCredential"})
	}
	if err != nil {
		return fmt.Errorf("read OTP issuance prerequisites: %w", err)
	}
	if hash.Valid {
		state.PasswordHash = hash.String
	}
	if version.Valid && version.Int16 > 0 {
		state.PasswordPepperVersion = uint16(version.Int16)
	}
	if lastSent.Valid {
		value := sqlUTC(lastSent.Time)
		state.LastSentAt = &value
	}
	if lockedUntil.Valid {
		value := sqlUTC(lockedUntil.Time)
		state.ResendLockedUntil = &value
	}
	var duplicates int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account WITH (UPDLOCK, HOLDLOCK) WHERE Email = @p1 AND NIK <> @p2`, state.Email, nik).Scan(&duplicates); err != nil {
		return fmt.Errorf("check activation email uniqueness: %w", err)
	}
	state.DuplicateEmail = duplicates > 0
	event := "OTPIssued"
	if state.Status == "InProgress" {
		event = "OTPResent"
	}
	issued, err := send(state)
	if err != nil {
		return tx.CommitFailure(ctx, err, auditRecord{Type: event, NIK: nik, FailureCategory: auditFailureCategory(err)})
	}
	if issued.ID == "" || issued.KeyVersion == 0 || issued.KeyVersion > 32767 || issued.SentAt.IsZero() || issued.SentAt.Before(now) || issued.ResendCount < 0 || issued.ResendCount > 5 {
		return tx.CommitFailure(ctx, errors.New("invalid issued OTP data"), auditRecord{Type: event, NIK: nik, FailureCategory: "Technical"})
	}
	_, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_otp SET Status = 'Invalidated', InvalidatedAt = @p1, TerminalAt = @p1 WHERE ActivationID = @p2 AND Status = 'Active'`, issued.SentAt.UTC(), activationID)
	if err != nil {
		return fmt.Errorf("invalidate previous OTP: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_account_otp (OTPID, ActivationID, OTPHash, OTPKeyVersion, Status, CreatedAt, OTPExpiresAt, EmailAtIssue) VALUES (@p1,@p2,@p3,@p4,'Active',@p5,@p6,@p7)`, issued.ID, activationID, issued.Hash[:], int16(issued.KeyVersion), issued.SentAt.UTC(), issued.SentAt.UTC().Add(5*time.Minute), state.Email)
	if err != nil {
		return fmt.Errorf("store issued OTP: %w", err)
	}
	_, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_activation SET Status = 'InProgress', LastSentAt = @p1, ResendCount = @p2, ResendLockedUntil = @p3, VerifiedEmail = NULL, EmailVerifiedAt = NULL WHERE ActivationID = @p4`, issued.SentAt.UTC(), issued.ResendCount, issued.ResendLockedUntil, activationID)
	if err != nil {
		return fmt.Errorf("update activation issuance: %w", err)
	}
	if _, err = tx.RecordAudit(ctx, auditRecord{Type: event, NIK: nik, Outcome: "Success"}); err != nil {
		return fmt.Errorf("audit OTP issuance: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit OTP issuance: %w", err)
	}
	return nil
}

func sqlUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

// Complete replaces the temporary password and marks activation complete in
// one transaction, after rechecking membership, OTP and email uniqueness.
func (r *ActivationRepository) Complete(ctx context.Context, activationID string, credentialHash [sha256.Size]byte, passwordHash string, pepperVersion uint16, now time.Time) (resultErr error) {
	if r == nil || r.db == nil || activationID == "" || passwordHash == "" || pepperVersion == 0 || pepperVersion > 32767 || now.IsZero() {
		return errors.New("invalid activation completion arguments")
	}
	tx, err := beginAuditTx(ctx, r.db, &sql.TxOptions{Isolation: sql.LevelSerializable}, r.sink)
	if err != nil {
		return fmt.Errorf("begin activation completion: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var nik, email, status string
	var memberStatus int16
	var activationDate, verifiedAt sql.NullTime
	var verifiedEmail sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT a.NIK, a.Email, p.Status, m.Status, a.ActivationDate, p.VerifiedEmail, p.EmailVerifiedAt
FROM dbo.tbl_account_activation p WITH (UPDLOCK, HOLDLOCK)
JOIN dbo.tbl_account a WITH (UPDLOCK, HOLDLOCK) ON a.NIK = p.NIK
JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK = a.NIK
WHERE p.ActivationID = @p1 AND p.ActivationCredentialHash = @p2 AND p.CredentialExpiresAt > @p3`, activationID, credentialHash[:], now.UTC()).Scan(&nik, &email, &status, &memberStatus, &activationDate, &verifiedEmail, &verifiedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return tx.CommitFailure(ctx, ErrActivationCredentialInvalid, auditRecord{Type: "ActivationCompleted", FailureCategory: "InvalidCredential"})
	}
	if err != nil {
		return fmt.Errorf("read activation completion prerequisites: %w", err)
	}
	if status == "Activated" && activationDate.Valid {
		return nil
	}
	if status != "InProgress" || activationDate.Valid || memberStatus != 1 {
		return tx.CommitFailure(ctx, ErrActivationPrerequisite, auditRecord{Type: "ActivationCompleted", NIK: nik, FailureCategory: "Prerequisite"})
	}
	if !verifiedAt.Valid || !verifiedEmail.Valid || verifiedEmail.String != email {
		return tx.CommitFailure(ctx, ErrActivationPrerequisite, auditRecord{Type: "ActivationCompleted", NIK: nik, FailureCategory: "Prerequisite"})
	}
	var duplicates int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account WITH (UPDLOCK, HOLDLOCK) WHERE Email = @p1 AND NIK <> @p2`, email, nik).Scan(&duplicates)
	if err != nil {
		return fmt.Errorf("check activation email uniqueness: %w", err)
	}
	if duplicates > 0 {
		return tx.CommitFailure(ctx, ErrActivationEmailDuplicate, auditRecord{Type: "ActivationCompleted", NIK: nik, FailureCategory: "DuplicateEmail"})
	}
	_, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account SET PasswordHash = @p1, PasswordPepperVersion = @p2, EmailVerifiedAt = @p3, ActivationDate = @p3, UpdatedAt = @p3 WHERE NIK = @p4`, passwordHash, int16(pepperVersion), now.UTC(), nik)
	if err != nil {
		return fmt.Errorf("update activated account: %w", err)
	}
	_, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_activation SET Status = 'Activated', CompletedAt = @p1 WHERE ActivationID = @p2`, now.UTC(), activationID)
	if err != nil {
		return fmt.Errorf("complete activation: %w", err)
	}
	if _, err = tx.RecordAudit(ctx, auditRecord{Type: "ActivationCompleted", NIK: nik, Outcome: "Success"}); err != nil {
		return fmt.Errorf("audit activation completion: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit activation completion: %w", err)
	}
	return nil
}

// VerifyOTP performs the service-supplied state transition under row locks.
// The callback runs before commit and must not perform network I/O.
func (r *ActivationRepository) VerifyOTP(ctx context.Context, activationID string, credentialHash [sha256.Size]byte, now time.Time, decide func(domain.ActivationOTPState) (domain.ActivationOTPDecision, error)) (_ bool, resultErr error) {
	if r == nil || r.db == nil || activationID == "" || now.IsZero() || decide == nil {
		return false, errors.New("invalid OTP verification arguments")
	}
	tx, err := beginAuditTx(ctx, r.db, &sql.TxOptions{Isolation: sql.LevelSerializable}, r.sink)
	if err != nil {
		return false, fmt.Errorf("begin OTP verification: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var otpID, nik, currentEmail string
	var issueEmail sql.NullString
	var hash []byte
	var version int16
	var state domain.ActivationOTPState
	err = tx.QueryRowContext(ctx, `SELECT CONVERT(varchar(36), o.OTPID), o.OTPHash, o.OTPKeyVersion, o.OTPExpiresAt, o.FailedAttempts, a.NIK, ac.Email, o.EmailAtIssue
FROM dbo.tbl_account_activation a WITH (UPDLOCK, HOLDLOCK)
JOIN dbo.tbl_account_otp o WITH (UPDLOCK, HOLDLOCK) ON o.ActivationID = a.ActivationID
JOIN dbo.tbl_account ac WITH (UPDLOCK, HOLDLOCK) ON ac.NIK = a.NIK
WHERE a.ActivationID = @p1 AND a.ActivationCredentialHash = @p2 AND a.CredentialExpiresAt > @p3
  AND a.Status IN ('Ready', 'InProgress') AND o.Status = 'Active'`, activationID, credentialHash[:], now.UTC()).Scan(&otpID, &hash, &version, &state.ExpiresAt, &state.FailedAttempts, &nik, &currentEmail, &issueEmail)
	if errors.Is(err, sql.ErrNoRows) {
		return false, tx.CommitFailure(ctx, nil, auditRecord{Type: "OTPVerify", FailureCategory: "InvalidCredential"})
	}
	if err != nil {
		return false, fmt.Errorf("read active OTP: %w", err)
	}
	if !issueEmail.Valid || issueEmail.String != currentEmail {
		return false, tx.CommitFailure(ctx, nil, auditRecord{Type: "OTPVerify", NIK: nik, FailureCategory: "EmailMismatch"})
	}
	if len(hash) != sha256.Size || version <= 0 {
		return false, tx.CommitFailure(ctx, errors.New("invalid stored OTP data"), auditRecord{Type: "OTPVerify", NIK: nik, FailureCategory: "Technical"})
	}
	copy(state.Hash[:], hash)
	state.KeyVersion = uint16(version)
	// SQL Server datetime2 stores UTC in this schema and carries no timezone.
	state.ExpiresAt = time.Date(state.ExpiresAt.Year(), state.ExpiresAt.Month(), state.ExpiresAt.Day(), state.ExpiresAt.Hour(), state.ExpiresAt.Minute(), state.ExpiresAt.Second(), state.ExpiresAt.Nanosecond(), time.UTC)
	decision, err := decide(state)
	if err != nil {
		return false, tx.CommitFailure(ctx, err, auditRecord{Type: "OTPVerify", NIK: nik, FailureCategory: auditFailureCategory(err)})
	}
	if decision.FailedAttempts < 0 || decision.FailedAttempts > 3 || (decision.Status != "Active" && decision.Status != "Verified" && decision.Status != "Expired" && decision.Status != "Locked") || (decision.Status == "Active") != (decision.TerminalAt == nil) || (decision.Status == "Verified") != (decision.VerifiedAt != nil) {
		return false, tx.CommitFailure(ctx, errors.New("invalid OTP transition"), auditRecord{Type: "OTPVerify", NIK: nik, FailureCategory: "Technical"})
	}
	_, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_otp SET Status = @p1, FailedAttempts = @p2, VerifiedAt = @p3, TerminalAt = @p4 WHERE OTPID = @p5`, decision.Status, decision.FailedAttempts, decision.VerifiedAt, decision.TerminalAt, otpID)
	if err != nil {
		return false, fmt.Errorf("update OTP state: %w", err)
	}
	if decision.Status == "Verified" {
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_activation SET VerifiedEmail=@p1, EmailVerifiedAt=@p2 WHERE ActivationID=@p3`, issueEmail.String, decision.VerifiedAt, activationID); err != nil {
			return false, fmt.Errorf("store activation verification: %w", err)
		}
	}
	outcome, category := "Failed", decision.Status
	if decision.Status == "Verified" {
		outcome, category = "Success", ""
	}
	if _, err = tx.RecordAudit(ctx, auditRecord{Type: "OTPVerify", NIK: nik, Outcome: outcome, FailureCategory: category}); err != nil {
		return false, fmt.Errorf("audit OTP verification: %w", err)
	}
	if decision.Status == "Expired" || decision.Status == "Locked" {
		event := "OTPExpired"
		if decision.Status == "Locked" {
			event = "OTPLocked"
		}
		if _, err = tx.RecordAudit(ctx, auditRecord{Type: event, NIK: nik, Outcome: "Failed", FailureCategory: decision.Status}); err != nil {
			return false, fmt.Errorf("audit terminal OTP: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return false, fmt.Errorf("commit OTP verification: %w", err)
	}
	return decision.Status == "Verified", nil
}

// StartOrRotate serializes activation starts for one account. Only the
// credential digest is persisted. Rotation invalidates prior OTP evidence while
// preserving resend limits for the existing open process.
func (r *ActivationRepository) StartOrRotate(ctx context.Context, nik, newID string, credentialHash [sha256.Size]byte, issuedAt, expiresAt time.Time, verify func(string, uint16) (bool, error)) (_ string, resultErr error) {
	if r == nil || r.db == nil || nik == "" || newID == "" || issuedAt.IsZero() || !expiresAt.After(issuedAt) || verify == nil {
		return "", errors.New("invalid activation start arguments")
	}
	tx, err := beginAuditTx(ctx, r.db, &sql.TxOptions{Isolation: sql.LevelSerializable}, r.sink)
	if err != nil {
		return "", fmt.Errorf("begin activation transaction: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var passwordHash sql.NullString
	var accountNIK sql.NullString
	var pepperVersion sql.NullInt16
	var activationDate sql.NullTime
	var memberStatus int16
	err = tx.QueryRowContext(ctx, `SELECT a.NIK,a.PasswordHash,a.PasswordPepperVersion,a.ActivationDate,m.Status
FROM dbo.dbAnggota m WITH (HOLDLOCK)
LEFT JOIN dbo.tbl_account a WITH (UPDLOCK,HOLDLOCK) ON a.NIK=m.NIK WHERE m.NIK=@p1`, nik).Scan(&accountNIK, &passwordHash, &pepperVersion, &activationDate, &memberStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return "", tx.CommitFailure(ctx, domain.ErrInvalidCredentials, auditRecord{Type: "ActivationStart", FailureCategory: "Credentials"})
	}
	if err != nil {
		return "", fmt.Errorf("read activation account: %w", err)
	}
	if !accountNIK.Valid {
		return "", tx.CommitFailure(ctx, ErrActivationNotPrepared, auditRecord{Type: "ActivationStart", FailureCategory: "NotPrepared"})
	}
	nik = accountNIK.String
	if memberStatus != 1 {
		return "", tx.CommitFailure(ctx, domain.ErrMemberInactive, auditRecord{Type: "ActivationStart", NIK: nik, FailureCategory: "Inactive"})
	}
	matched, err := verify(passwordHash.String, uint16(pepperVersion.Int16))
	if err != nil {
		return "", tx.CommitFailure(ctx, fmt.Errorf("verify temporary password: %w", err), auditRecord{Type: "ActivationStart", NIK: nik, FailureCategory: "Technical"})
	}
	if !matched {
		if _, err = tx.RecordAudit(ctx, auditRecord{Type: "ActivationStart", NIK: nik, Outcome: "Failed", FailureCategory: "Credentials"}); err != nil {
			return "", fmt.Errorf("audit failed activation start: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return "", fmt.Errorf("commit failed activation start: %w", err)
		}
		return "", ErrActivationPasswordInvalid
	}
	if activationDate.Valid {
		return "", tx.CommitFailure(ctx, ErrAlreadyActivated, auditRecord{Type: "ActivationStart", NIK: nik, FailureCategory: "AlreadyActivated"})
	}
	var activationID string
	err = tx.QueryRowContext(ctx, `SELECT CONVERT(varchar(36), ActivationID) FROM dbo.tbl_account_activation WITH (UPDLOCK, HOLDLOCK) WHERE NIK = @p1 AND Status IN ('Ready', 'InProgress')`, nik).Scan(&activationID)
	if errors.Is(err, sql.ErrNoRows) {
		activationID = newID
		_, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_account_activation (ActivationID, NIK, Status, ActivationCredentialHash, CredentialExpiresAt, CreatedAt) VALUES (@p1, @p2, 'Ready', @p3, @p4, @p5)`, activationID, nik, credentialHash[:], expiresAt.UTC(), issuedAt.UTC())
	} else if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_activation SET ActivationCredentialHash = @p1, CredentialExpiresAt = @p2, VerifiedEmail = NULL, EmailVerifiedAt = NULL WHERE ActivationID = @p3`, credentialHash[:], expiresAt.UTC(), activationID)
		if err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_otp SET Status='Invalidated', InvalidatedAt=@p1, TerminalAt=@p1 WHERE ActivationID=@p2 AND Status='Active'`, issuedAt.UTC(), activationID)
		}
	}
	if err != nil {
		return "", fmt.Errorf("persist activation credential: %w", err)
	}
	if _, err = tx.RecordAudit(ctx, auditRecord{Type: "ActivationStart", NIK: nik, Outcome: "Success"}); err != nil {
		return "", fmt.Errorf("audit activation start: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit activation transaction: %w", err)
	}
	return strings.ToLower(activationID), nil
}
