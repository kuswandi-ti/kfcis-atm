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

// PasswordManagementRepository persists reset state and updates internal account/session rows.
type PasswordManagementRepository struct{ db *sql.DB }

func NewPasswordManagementRepository(db *sql.DB) (*PasswordManagementRepository, error) {
	if db == nil {
		return nil, errors.New("password management repository requires a database handle")
	}
	return &PasswordManagementRepository{db: db}, nil
}

// IssuePasswordReset records every accepted request and issues a token only for one active account.
func (r *PasswordManagementRepository) IssuePasswordReset(ctx context.Context, email, requestID string, tokenHash [sha256.Size]byte, now time.Time) (_ *domain.PasswordResetDelivery, resultErr error) {
	if r == nil || r.db == nil || email == "" || requestID == "" || now.IsZero() {
		return nil, errors.New("invalid password reset request")
	}
	emailHash := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("begin password reset request: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)

	windowStart := now.UTC()
	var lastWindow sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT TOP (1) WindowStartedAt FROM dbo.tbl_account_password_reset WITH (UPDLOCK,HOLDLOCK) WHERE EmailHash=@p1 ORDER BY WindowStartedAt DESC`, emailHash[:]).Scan(&lastWindow)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("read password reset window: %w", err)
	}
	if lastWindow.Valid && now.UTC().Before(sqlUTC(lastWindow.Time).Add(time.Hour)) {
		windowStart = sqlUTC(lastWindow.Time)
		var count int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account_password_reset WITH (UPDLOCK,HOLDLOCK) WHERE EmailHash=@p1 AND WindowStartedAt=@p2`, emailHash[:], windowStart).Scan(&count); err != nil {
			return nil, fmt.Errorf("count password reset requests: %w", err)
		}
		if count >= 3 {
			return nil, domain.ErrPasswordResetRateLimited
		}
	}

	var nik, registeredEmail string
	var memberStatus int16
	var activated sql.NullTime
	var passwordHash sql.NullString
	rows, err := tx.QueryContext(ctx, `SELECT TOP (2) a.NIK,a.Email,m.Status,a.ActivationDate,a.PasswordHash
FROM dbo.tbl_account a WITH (UPDLOCK,HOLDLOCK)
JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK=a.NIK
WHERE LOWER(LTRIM(RTRIM(a.Email)))=@p1 ORDER BY a.NIK`, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return nil, fmt.Errorf("find password reset account: %w", err)
	}
	matchCount := 0
	for rows.Next() {
		matchCount++
		if matchCount == 1 {
			if err = rows.Scan(&nik, &registeredEmail, &memberStatus, &activated, &passwordHash); err != nil {
				return nil, errors.Join(fmt.Errorf("read password reset account: %w", err), rows.Close())
			}
		}
	}
	if err = rows.Err(); err != nil {
		return nil, errors.Join(fmt.Errorf("iterate password reset accounts: %w", err), rows.Close())
	}
	if err = rows.Close(); err != nil {
		return nil, fmt.Errorf("close password reset accounts: %w", err)
	}
	eligible := matchCount == 1 && memberStatus == 1 && activated.Valid && passwordHash.Valid
	var delivery *domain.PasswordResetDelivery
	var accountNIK, expires any
	var tokenValue []byte
	deliveryStatus := "NotApplicable"
	if eligible {
		accountNIK = nik
		tokenValue = tokenHash[:]
		expires = now.UTC().Add(30 * time.Minute)
		deliveryStatus = "Pending"
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_password_reset SET Status='Superseded',RevokedAt=@p1 WHERE NIK=@p2 AND Status='Issued'`, now.UTC(), nik); err != nil {
			return nil, fmt.Errorf("supersede previous reset token: %w", err)
		}
		delivery = &domain.PasswordResetDelivery{RequestID: requestID, Email: registeredEmail}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_account_password_reset (ResetRequestID,NIK,EmailHash,WindowStartedAt,TokenHash,CreatedAt,ExpiresAt,Status,DeliveryStatus)
VALUES (@p1,@p2,@p3,@p4,@p5,@p6,@p7,'Issued',@p8)`, requestID, accountNIK, emailHash[:], windowStart, tokenValue, now.UTC(), expires, deliveryStatus); err != nil {
		return nil, fmt.Errorf("store password reset request: %w", err)
	}
	var auditNIK any
	if eligible {
		auditNIK = nik
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,RequestID) VALUES ('PasswordResetRequested',@p1,'Success',NULLIF(@p2,''))`, auditNIK, domain.RequestID(ctx)); err != nil {
		return nil, fmt.Errorf("audit password reset request: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit password reset request: %w", err)
	}
	return delivery, nil
}

// RecordPasswordResetDelivery records provider acceptance without token/link material.
func (r *PasswordManagementRepository) RecordPasswordResetDelivery(ctx context.Context, requestID string, delivered bool) error {
	if r == nil || r.db == nil || requestID == "" {
		return errors.New("invalid password reset delivery update")
	}
	status, event, category, outcome := "Failed", "PasswordResetEmailFailed", "EmailDelivery", "Failed"
	if delivered {
		status, event, category, outcome = "Accepted", "PasswordResetEmailAccepted", "", "Success"
	}
	if _, err := r.db.ExecContext(ctx, `UPDATE dbo.tbl_account_password_reset SET DeliveryStatus=@p1 WHERE ResetRequestID=@p2 AND NIK IS NOT NULL`, status, requestID); err != nil {
		return fmt.Errorf("record password reset delivery: %w", err)
	}
	if _, err := r.db.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,NULLIF(@p3,''),NULLIF(@p4,''))`, event, outcome, category, domain.RequestID(ctx)); err != nil {
		return fmt.Errorf("audit password reset delivery: %w", err)
	}
	return nil
}

// ValidatePasswordReset checks current reset-token validity and member status.
func (r *PasswordManagementRepository) ValidatePasswordReset(ctx context.Context, tokenHash [sha256.Size]byte, now time.Time) error {
	if r == nil || r.db == nil || now.IsZero() {
		return domain.ErrPasswordResetTokenInvalid
	}
	var valid bool
	err := r.db.QueryRowContext(ctx, `SELECT CASE WHEN p.Status='Issued' AND p.RevokedAt IS NULL AND p.ExpiresAt>@p2 AND m.Status=1 AND a.ActivationDate IS NOT NULL THEN CAST(1 AS bit) ELSE CAST(0 AS bit) END
FROM dbo.tbl_account_password_reset p JOIN dbo.tbl_account a ON a.NIK=p.NIK JOIN dbo.dbAnggota m ON m.NIK=a.NIK WHERE p.TokenHash=@p1`, tokenHash[:], now.UTC()).Scan(&valid)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !valid) {
		return domain.ErrPasswordResetTokenInvalid
	}
	if err != nil {
		return fmt.Errorf("validate password reset token: %w", err)
	}
	return nil
}

// PasswordResetStatus permits read-only status checks after an uncertain completion.
func (r *PasswordManagementRepository) PasswordResetStatus(ctx context.Context, requestID string, tokenHash [sha256.Size]byte, now time.Time) (domain.PasswordResetStatus, error) {
	if r == nil || r.db == nil || requestID == "" || now.IsZero() {
		return domain.PasswordResetStatus{}, domain.ErrPasswordResetTokenInvalid
	}
	var status string
	var expires sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT Status,ExpiresAt FROM dbo.tbl_account_password_reset WHERE ResetRequestID=@p1 AND TokenHash=@p2`, requestID, tokenHash[:]).Scan(&status, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.PasswordResetStatus{}, domain.ErrPasswordResetTokenInvalid
	}
	if err != nil {
		return domain.PasswordResetStatus{}, fmt.Errorf("read password reset status: %w", err)
	}
	switch {
	case status == "Superseded":
		return domain.PasswordResetStatus{Status: "superseded"}, nil
	case status == "Completed":
		return domain.PasswordResetStatus{Status: "completed"}, nil
	case !expires.Valid || !now.UTC().Before(sqlUTC(expires.Time)):
		return domain.PasswordResetStatus{Status: "expired"}, nil
	default:
		return domain.PasswordResetStatus{Status: "pending"}, nil
	}
}

// CompletePasswordReset updates the password, consumes the token, and revokes every session atomically.
func (r *PasswordManagementRepository) CompletePasswordReset(ctx context.Context, tokenHash [sha256.Size]byte, password []byte, now time.Time, hash func([]byte) (string, uint16, error)) (resultErr error) {
	if r == nil || r.db == nil || len(password) == 0 || now.IsZero() || hash == nil {
		return domain.ErrPasswordResetTokenInvalid
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("begin password reset completion: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var requestID, nik, status string
	var revoked, expires, activated sql.NullTime
	var memberStatus int16
	err = tx.QueryRowContext(ctx, `SELECT CONVERT(varchar(36),p.ResetRequestID),p.NIK,p.Status,p.RevokedAt,p.ExpiresAt,m.Status,a.ActivationDate
FROM dbo.tbl_account_password_reset p WITH (UPDLOCK,HOLDLOCK)
JOIN dbo.tbl_account a WITH (UPDLOCK,HOLDLOCK) ON a.NIK=p.NIK
JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK=a.NIK
WHERE p.TokenHash=@p1`, tokenHash[:]).Scan(&requestID, &nik, &status, &revoked, &expires, &memberStatus, &activated)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrPasswordResetTokenInvalid
	}
	if err != nil {
		return fmt.Errorf("read password reset completion: %w", err)
	}
	if status != "Issued" || revoked.Valid || !expires.Valid || !now.UTC().Before(sqlUTC(expires.Time)) {
		return domain.ErrPasswordResetTokenInvalid
	}
	if memberStatus != 1 {
		return domain.ErrMemberInactive
	}
	if !activated.Valid {
		return domain.ErrPasswordResetTokenInvalid
	}
	passwordHash, version, err := hash(password)
	if err != nil {
		return fmt.Errorf("hash reset password: %w", err)
	}
	if version == 0 || version > 32767 {
		return errors.New("password pepper version is invalid")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account SET PasswordHash=@p1,PasswordPepperVersion=@p2,UpdatedAt=@p3 WHERE NIK=@p4`, passwordHash, int16(version), now.UTC(), nik); err != nil {
		return fmt.Errorf("update account password: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_password_reset SET Status='Completed',UsedAt=@p1 WHERE ResetRequestID=@p2 AND Status='Issued' AND RevokedAt IS NULL`, now.UTC(), requestID); err != nil {
		return fmt.Errorf("consume password reset token: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='PasswordReset' WHERE NIK=@p2 AND RevokedAt IS NULL`, now.UTC(), nik); err != nil {
		return fmt.Errorf("revoke sessions after password reset: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_refresh_token SET RevokedAt=@p1 WHERE NIK=@p2 AND RevokedAt IS NULL`, now.UTC(), nik); err != nil {
		return fmt.Errorf("revoke refresh tokens after password reset: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,RequestID) VALUES ('PasswordResetCompleted',@p1,'Success',NULLIF(@p2,''))`, nik, domain.RequestID(ctx)); err != nil {
		return fmt.Errorf("audit password reset completion: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit password reset completion: %w", err)
	}
	return nil
}

// ChangePassword verifies the current password and changes it while retaining the caller session.
func (r *PasswordManagementRepository) ChangePassword(ctx context.Context, tokenDigest [sha256.Size]byte, currentPassword, newPassword []byte, now time.Time, verify func([]byte, string, uint16) (bool, error), hash func([]byte) (string, uint16, error)) (_ string, resultErr error) {
	if r == nil || r.db == nil || len(currentPassword) == 0 || len(newPassword) == 0 || now.IsZero() || verify == nil || hash == nil {
		return "", domain.ErrSessionInvalid
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return "", fmt.Errorf("begin password change: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var nik, sessionID, email, storedHash string
	var version int16
	var revoked sql.NullTime
	var accessExpiry, refreshExpiry time.Time
	var memberStatus int16
	err = tx.QueryRowContext(ctx, `SELECT s.NIK,CONVERT(varchar(36),s.SessionID),s.RevokedAt,s.AccessTokenExpiresAt,s.RefreshExpiresAt,a.Email,a.PasswordHash,a.PasswordPepperVersion,m.Status
FROM dbo.tbl_account_session s WITH (UPDLOCK,HOLDLOCK)
JOIN dbo.tbl_account a WITH (UPDLOCK,HOLDLOCK) ON a.NIK=s.NIK
JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK=a.NIK WHERE s.AccessTokenHash=@p1`, tokenDigest[:]).Scan(&nik, &sessionID, &revoked, &accessExpiry, &refreshExpiry, &email, &storedHash, &version, &memberStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrSessionInvalid
	}
	if err != nil {
		return "", fmt.Errorf("read password change account: %w", err)
	}
	if revoked.Valid || !now.UTC().Before(sqlUTC(accessExpiry)) || !now.UTC().Before(sqlUTC(refreshExpiry)) {
		return "", domain.ErrSessionInvalid
	}
	if memberStatus != 1 {
		return "", domain.ErrMemberInactive
	}
	matched, err := verify(currentPassword, storedHash, uint16(version))
	if err != nil {
		return "", fmt.Errorf("verify current password: %w", err)
	}
	if !matched {
		return "", domain.ErrPasswordCurrentInvalid
	}
	same, err := verify(newPassword, storedHash, uint16(version))
	if err != nil {
		return "", fmt.Errorf("compare new password: %w", err)
	}
	if same {
		return "", domain.ErrPasswordUnchanged
	}
	newHash, newVersion, err := hash(newPassword)
	if err != nil {
		return "", fmt.Errorf("hash new password: %w", err)
	}
	if newVersion == 0 || newVersion > 32767 {
		return "", errors.New("password pepper version is invalid")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account SET PasswordHash=@p1,PasswordPepperVersion=@p2,UpdatedAt=@p3 WHERE NIK=@p4`, newHash, int16(newVersion), now.UTC(), nik); err != nil {
		return "", fmt.Errorf("update account password: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='PasswordChanged' WHERE NIK=@p2 AND SessionID<>@p3 AND RevokedAt IS NULL`, now.UTC(), nik, sessionID); err != nil {
		return "", fmt.Errorf("revoke other sessions: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_refresh_token SET RevokedAt=@p1 WHERE NIK=@p2 AND SessionID<>@p3 AND RevokedAt IS NULL`, now.UTC(), nik, sessionID); err != nil {
		return "", fmt.Errorf("revoke other refresh tokens: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,SessionID,Outcome,RequestID) VALUES ('PasswordChanged',@p1,@p2,'Success',NULLIF(@p3,''))`, nik, sessionID, domain.RequestID(ctx)); err != nil {
		return "", fmt.Errorf("audit password change: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("commit password change: %w", err)
	}
	return email, nil
}

// RecordPasswordChangeEmailFailure adds a safe audit event after the committed password update.
func (r *PasswordManagementRepository) RecordPasswordChangeEmailFailure(ctx context.Context, tokenDigest [sha256.Size]byte) error {
	if r == nil || r.db == nil {
		return errors.New("password management repository unavailable")
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID)
SELECT 'PasswordChangeEmailFailed',NIK,'Failed','EmailDelivery',NULLIF(@p2,'') FROM dbo.tbl_account_session WHERE AccessTokenHash=@p1`, tokenDigest[:], domain.RequestID(ctx))
	if err != nil {
		return fmt.Errorf("audit password change email failure: %w", err)
	}
	return nil
}
