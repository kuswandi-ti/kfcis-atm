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

type SessionRepository struct{ db *sql.DB }

func NewSessionRepository(db *sql.DB) (*SessionRepository, error) {
	if db == nil {
		return nil, errors.New("session repository requires a database handle")
	}
	return &SessionRepository{db: db}, nil
}

// RateLimitSessionID resolves a token digest to its session without trusting
// a client-provided session identifier. Empty means no matching token.
func (r *SessionRepository) RateLimitSessionID(ctx context.Context, digest [sha256.Size]byte, refresh bool) (string, error) {
	if r == nil || r.db == nil {
		return "", errors.New("session repository unavailable")
	}
	query := `SELECT CONVERT(varchar(36),SessionID) FROM dbo.tbl_account_session WHERE AccessTokenHash=@p1`
	if refresh {
		query = `SELECT CONVERT(varchar(36),SessionID) FROM dbo.tbl_account_refresh_token WHERE TokenHash=@p1`
	}
	var id string
	err := r.db.QueryRowContext(ctx, query, digest[:]).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("resolve session rate limit: %w", err)
	}
	return strings.ToLower(id), nil
}

// ReadDevices authenticates the caller and reads only devices owned by it.
// A nonempty target also verifies that the target belongs to the same account.
func (r *SessionRepository) ReadDevices(ctx context.Context, digest [sha256.Size]byte, target string, now time.Time) (_ []domain.ActiveDevice, _ bool, resultErr error) {
	if r == nil || r.db == nil || now.IsZero() {
		return nil, false, domain.ErrSessionInvalid
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, false, fmt.Errorf("begin device read: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var nik, currentDevice, sessionID string
	var revoked sql.NullTime
	var status int16
	var expired bool
	err = tx.QueryRowContext(ctx, `SELECT s.NIK,CONVERT(varchar(36),s.DeviceID),CONVERT(varchar(36),s.SessionID),s.RevokedAt,m.Status,
CASE WHEN s.AccessTokenExpiresAt<=@p2 OR s.RefreshExpiresAt<=@p2 THEN CAST(1 AS bit) ELSE CAST(0 AS bit) END
FROM dbo.tbl_account_session s WITH (UPDLOCK,HOLDLOCK) JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK=s.NIK WHERE s.AccessTokenHash=@p1`, digest[:], now.UTC()).Scan(&nik, &currentDevice, &sessionID, &revoked, &status, &expired)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, domain.ErrSessionInvalid
	}
	if err != nil {
		return nil, false, fmt.Errorf("read device caller: %w", err)
	}
	if status != 1 {
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='MemberInactive' WHERE NIK=@p2 AND RevokedAt IS NULL`, now.UTC(), nik); err != nil {
			return nil, false, fmt.Errorf("revoke inactive sessions: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "MemberInactive", nik, "Failed", "Inactive", domain.RequestID(ctx)); err != nil {
			return nil, false, fmt.Errorf("audit inactive member: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return nil, false, fmt.Errorf("commit inactive revocation: %w", err)
		}
		return nil, false, domain.ErrMemberInactive
	}
	if revoked.Valid || expired {
		return nil, false, domain.ErrSessionInvalid
	}
	refreshExpiry := now.UTC().Add(30 * 24 * time.Hour)
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET LastActiveAt=@p1,RefreshExpiresAt=@p2 WHERE SessionID=@p3`, now.UTC(), refreshExpiry, sessionID); err != nil {
		return nil, false, fmt.Errorf("update session activity: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_refresh_token SET ExpiresAt=@p1 WHERE SessionID=@p2 AND UsedAt IS NULL AND RevokedAt IS NULL`, refreshExpiry, sessionID); err != nil {
		return nil, false, fmt.Errorf("update refresh inactivity: %w", err)
	}
	if target != "" {
		var exists int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account_device WHERE DeviceID=@p1 AND NIK=@p2`, target, nik).Scan(&exists); err != nil {
			return nil, false, fmt.Errorf("check device ownership: %w", err)
		}
		if exists == 0 {
			return nil, false, domain.ErrDeviceNotFound
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT CONVERT(varchar(36),d.DeviceID),d.DeviceName,d.DeviceType,d.OperatingSystem,d.AppVersion,s.LastActiveAt
FROM dbo.tbl_account_device d JOIN dbo.tbl_account_session s ON s.DeviceID=d.DeviceID AND s.NIK=d.NIK
WHERE d.NIK=@p1 AND s.RevokedAt IS NULL AND s.RefreshExpiresAt>@p2`, nik, now.UTC())
	if err != nil {
		return nil, false, fmt.Errorf("read active devices: %w", err)
	}
	devices := make([]domain.ActiveDevice, 0)
	active := false
	for rows.Next() {
		var item domain.ActiveDevice
		var version sql.NullString
		if err = rows.Scan(&item.DeviceID, &item.DeviceName, &item.DeviceType, &item.OperatingSystem, &version, &item.LastActiveAt); err != nil {
			return nil, false, errors.Join(fmt.Errorf("scan active device: %w", err), rows.Close())
		}
		if version.Valid {
			value := version.String
			item.AppVersion = &value
		}
		item.LastActiveAt = sqlUTC(item.LastActiveAt)
		item.IsCurrent = strings.EqualFold(item.DeviceID, currentDevice)
		if target != "" && strings.EqualFold(item.DeviceID, target) {
			active = true
		}
		devices = append(devices, item)
	}
	if err = rows.Err(); err != nil {
		return nil, false, errors.Join(fmt.Errorf("iterate active devices: %w", err), rows.Close())
	}
	if err = rows.Close(); err != nil {
		return nil, false, fmt.Errorf("close active devices: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, false, fmt.Errorf("commit device read: %w", err)
	}
	return devices, active, nil
}

// LogoutDevices revokes a selected device or all other devices belonging to
// the authenticated account. The caller's current session is never revoked.
func (r *SessionRepository) LogoutDevices(ctx context.Context, digest [sha256.Size]byte, target string, others bool, now time.Time) (resultErr error) {
	if r == nil || r.db == nil || now.IsZero() || (!others && target == "") {
		return domain.ErrSessionInvalid
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("begin device logout: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var nik, sessionID, deviceID string
	var revoked sql.NullTime
	var expired bool
	var memberStatus int16
	err = tx.QueryRowContext(ctx, `SELECT s.NIK,CONVERT(varchar(36),s.SessionID),CONVERT(varchar(36),s.DeviceID),s.RevokedAt,m.Status,
CASE WHEN s.AccessTokenExpiresAt<=@p2 OR s.RefreshExpiresAt<=@p2 THEN CAST(1 AS bit) ELSE CAST(0 AS bit) END
FROM dbo.tbl_account_session s WITH (UPDLOCK,HOLDLOCK)
JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK=s.NIK WHERE s.AccessTokenHash=@p1`, digest[:], now.UTC()).Scan(&nik, &sessionID, &deviceID, &revoked, &memberStatus, &expired)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrSessionInvalid
	}
	if err != nil {
		return fmt.Errorf("read caller session: %w", err)
	}
	if memberStatus != 1 {
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='MemberInactive' WHERE NIK=@p2 AND RevokedAt IS NULL`, now.UTC(), nik); err != nil {
			return fmt.Errorf("revoke inactive sessions: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "MemberInactive", nik, "Failed", "Inactive", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit inactive member: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit inactive revocation: %w", err)
		}
		return domain.ErrMemberInactive
	}
	if revoked.Valid || expired {
		return domain.ErrSessionInvalid
	}
	event := "LogoutOtherDevices"
	if !others {
		var actualID string
		err = tx.QueryRowContext(ctx, `SELECT CONVERT(varchar(36),DeviceID) FROM dbo.tbl_account_device WITH (UPDLOCK,HOLDLOCK) WHERE DeviceID=@p1 AND NIK=@p2`, target, nik).Scan(&actualID)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrDeviceNotFound
		}
		if err != nil {
			return fmt.Errorf("read target device: %w", err)
		}
		if strings.EqualFold(actualID, deviceID) {
			return domain.ErrCannotRevokeCurrent
		}
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='DeviceLogout' WHERE NIK=@p2 AND DeviceID=@p3 AND SessionID<>@p4 AND RevokedAt IS NULL`, now.UTC(), nik, actualID, sessionID); err != nil {
			return fmt.Errorf("revoke target device: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE t SET t.RevokedAt=@p1 FROM dbo.tbl_account_refresh_token t JOIN dbo.tbl_account_session s ON s.SessionID=t.SessionID AND s.NIK=t.NIK WHERE s.NIK=@p2 AND s.DeviceID=@p3 AND s.SessionID<>@p4 AND t.RevokedAt IS NULL`, now.UTC(), nik, actualID, sessionID); err != nil {
			return fmt.Errorf("revoke target refresh tokens: %w", err)
		}
		event = "LogoutDevice"
	} else {
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='LogoutOthers' WHERE NIK=@p2 AND SessionID<>@p3 AND RevokedAt IS NULL`, now.UTC(), nik, sessionID); err != nil {
			return fmt.Errorf("revoke other sessions: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_refresh_token SET RevokedAt=@p1 WHERE NIK=@p2 AND SessionID<>@p3 AND RevokedAt IS NULL`, now.UTC(), nik, sessionID); err != nil {
			return fmt.Errorf("revoke other refresh tokens: %w", err)
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,SessionID,Outcome,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, event, nik, sessionID, "Success", domain.RequestID(ctx)); err != nil {
		return fmt.Errorf("audit device logout: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit device logout: %w", err)
	}
	return nil
}

// CreateLogin locks the account while checking credentials, lockout, and the
// active-device limit; it persists only token digests.
func (r *SessionRepository) CreateLogin(ctx context.Context, identity string, session domain.NewLoginSession, now time.Time, verify func(string, uint16) (bool, string, uint16, error)) (resultErr error) {
	if r == nil || r.db == nil || identity == "" || session.SessionID == "" || session.DeviceID == "" || session.Tokens.RefreshID == "" || now.IsZero() || verify == nil {
		return errors.New("invalid login arguments")
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("begin login: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	rows, err := tx.QueryContext(ctx, `SELECT a.NIK,a.PasswordHash,a.PasswordPepperVersion,a.ActivationDate,a.EmailVerifiedAt,a.FailedLoginAttempts,a.LockedUntil,m.Status,
CASE WHEN a.LockedUntil>@p2 THEN CAST(1 AS bit) ELSE CAST(0 AS bit) END
FROM dbo.tbl_account a WITH (UPDLOCK,HOLDLOCK) JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK=a.NIK
WHERE a.NIK=@p1 OR a.Email=@p1`, identity, now.UTC())
	if err != nil {
		return fmt.Errorf("find login account: %w", err)
	}
	var nik string
	var hash sql.NullString
	var pepper sql.NullInt16
	var activated, verified, lockedUntil sql.NullTime
	var attempts int
	var memberStatus int16
	var locked bool
	count := 0
	for rows.Next() {
		count++
		if count > 1 {
			break
		}
		if err = rows.Scan(&nik, &hash, &pepper, &activated, &verified, &attempts, &lockedUntil, &memberStatus, &locked); err != nil {
			return errors.Join(fmt.Errorf("read login account: %w", err), rows.Close())
		}
	}
	if err = rows.Err(); err != nil {
		return errors.Join(fmt.Errorf("iterate login accounts: %w", err), rows.Close())
	}
	if err = rows.Close(); err != nil {
		return fmt.Errorf("close login accounts: %w", err)
	}
	if count != 1 {
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,NULLIF(@p4,''))`, "Login", "Failed", "Credentials", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit unknown login: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit unknown login: %w", err)
		}
		return domain.ErrInvalidCredentials
	}
	if locked {
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "Login", nik, "Failed", "Locked", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit locked login: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit locked login: %w", err)
		}
		return domain.ErrAccountLocked
	}
	if memberStatus != 1 {
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='MemberInactive' WHERE NIK=@p2 AND RevokedAt IS NULL`, now.UTC(), nik); err != nil {
			return fmt.Errorf("revoke inactive sessions: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "Login", nik, "Failed", "Inactive", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit inactive login: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit inactive login: %w", err)
		}
		return domain.ErrMemberInactive
	}
	if !activated.Valid || !verified.Valid || !hash.Valid || !pepper.Valid || pepper.Int16 <= 0 {
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "Login", nik, "Failed", "NotActivated", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit unactivated login: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit unactivated login: %w", err)
		}
		return domain.ErrAccountNotActivated
	}
	if lockedUntil.Valid {
		attempts = 0
	}
	matched, rehash, newVersion, err := verify(hash.String, uint16(pepper.Int16))
	if err != nil {
		return fmt.Errorf("verify login password: %w", err)
	}
	if !matched {
		attempts++
		var nextLock any
		if attempts >= 3 {
			nextLock = now.UTC().Add(time.Hour)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account SET FailedLoginAttempts=@p1,LockedUntil=@p2 WHERE NIK=@p3`, attempts, nextLock, nik); err != nil {
			return fmt.Errorf("update login attempts: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "Login", nik, "Failed", "Credentials", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit failed login: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit failed login: %w", err)
		}
		return domain.ErrInvalidCredentials
	}
	if rehash != "" {
		if newVersion == 0 || newVersion > 32767 {
			return errors.New("invalid password pepper version")
		}
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account SET PasswordHash=@p1,PasswordPepperVersion=@p2,UpdatedAt=@p3 WHERE NIK=@p4`, rehash, int16(newVersion), now.UTC(), nik); err != nil {
			return fmt.Errorf("rehash login password: %w", err)
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account SET FailedLoginAttempts=0,LockedUntil=NULL WHERE NIK=@p1`, nik); err != nil {
		return fmt.Errorf("reset login attempts: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `SAVE TRANSACTION before_device_changes`); err != nil {
		return fmt.Errorf("save login device state: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='Expired' WHERE NIK=@p2 AND RevokedAt IS NULL AND RefreshExpiresAt<=@p1`, now.UTC(), nik); err != nil {
		return fmt.Errorf("expire inactive sessions: %w", err)
	}
	var deviceID string
	err = tx.QueryRowContext(ctx, `SELECT CONVERT(varchar(36),DeviceID) FROM dbo.tbl_account_device WITH (UPDLOCK,HOLDLOCK) WHERE NIK=@p1 AND DeviceIdentifier=@p2`, nik, session.Device.Identifier).Scan(&deviceID)
	if errors.Is(err, sql.ErrNoRows) {
		deviceID = session.DeviceID
		_, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_account_device (DeviceID,NIK,DeviceIdentifier,DeviceName,DeviceType,OperatingSystem,AppVersion,CreatedAt,LastLoginAt,LastActiveAt) VALUES (@p1,@p2,@p3,@p4,@p5,@p6,@p7,@p8,@p8,@p8)`, deviceID, nik, session.Device.Identifier, session.Device.Name, session.Device.Type, session.Device.OperatingSystem, session.Device.AppVersion, now.UTC())
	} else if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_device SET DeviceName=@p1,DeviceType=@p2,OperatingSystem=@p3,AppVersion=@p4,LastLoginAt=@p5,LastActiveAt=@p5,RevokedAt=NULL WHERE DeviceID=@p6 AND NIK=@p7`, session.Device.Name, session.Device.Type, session.Device.OperatingSystem, session.Device.AppVersion, now.UTC(), deviceID, nik)
	}
	if err != nil {
		return fmt.Errorf("store login device: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='Replaced' WHERE NIK=@p2 AND DeviceID=@p3 AND RevokedAt IS NULL`, now.UTC(), nik, deviceID); err != nil {
		return fmt.Errorf("replace device session: %w", err)
	}
	var active int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM dbo.tbl_account_session WITH (UPDLOCK,HOLDLOCK) WHERE NIK=@p1 AND RevokedAt IS NULL AND RefreshExpiresAt>@p2`, nik, now.UTC()).Scan(&active); err != nil {
		return fmt.Errorf("count active devices: %w", err)
	}
	if active >= 5 {
		if _, err = tx.ExecContext(ctx, `ROLLBACK TRANSACTION before_device_changes`); err != nil {
			return fmt.Errorf("roll back rejected device changes: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "Login", nik, "Failed", "DeviceLimit", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit device limit: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit device limit rejection: %w", err)
		}
		return domain.ErrDeviceLimit
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_account_session (SessionID,NIK,DeviceID,AccessTokenHash,AccessTokenExpiresAt,CreatedAt,LastActiveAt,RefreshExpiresAt) VALUES (@p1,@p2,@p3,@p4,@p5,@p6,@p6,@p7)`, session.SessionID, nik, deviceID, session.Tokens.Access[:], session.Tokens.AccessExpiresAt.UTC(), now.UTC(), session.Tokens.RefreshExpiresAt.UTC()); err != nil {
		return fmt.Errorf("store login session: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_account_refresh_token (RefreshTokenID,SessionID,NIK,TokenHash,CreatedAt,ExpiresAt) VALUES (@p1,@p2,@p3,@p4,@p5,@p6)`, session.Tokens.RefreshID, session.SessionID, nik, session.Tokens.Refresh[:], now.UTC(), session.Tokens.RefreshExpiresAt.UTC()); err != nil {
		return fmt.Errorf("store login refresh token: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,DeviceID,SessionID,Outcome,RequestID) VALUES (@p1,@p2,@p3,@p4,@p5,NULLIF(@p6,''))`, "Login", nik, deviceID, session.SessionID, "Success", domain.RequestID(ctx)); err != nil {
		return fmt.Errorf("audit login: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit login: %w", err)
	}
	return nil
}

// LogoutCurrent revokes the session found by access-token digest.
func (r *SessionRepository) LogoutCurrent(ctx context.Context, digest [sha256.Size]byte, now time.Time) (resultErr error) {
	if r == nil || r.db == nil || now.IsZero() {
		return domain.ErrSessionInvalid
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("begin logout: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var sessionID, nik string
	var revoked sql.NullTime
	var expired bool
	err = tx.QueryRowContext(ctx, `SELECT CONVERT(varchar(36),SessionID),NIK,RevokedAt,
CASE WHEN AccessTokenExpiresAt<=@p2 OR RefreshExpiresAt<=@p2 THEN CAST(1 AS bit) ELSE CAST(0 AS bit) END
FROM dbo.tbl_account_session WITH (UPDLOCK,HOLDLOCK) WHERE AccessTokenHash=@p1`, digest[:], now.UTC()).Scan(&sessionID, &nik, &revoked, &expired)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrSessionInvalid
	}
	if err != nil {
		return fmt.Errorf("read logout session: %w", err)
	}
	if revoked.Valid {
		return nil
	}
	if expired {
		return domain.ErrSessionInvalid
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='Logout' WHERE SessionID=@p2 AND RevokedAt IS NULL`, now.UTC(), sessionID); err != nil {
		return fmt.Errorf("revoke logout session: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_refresh_token SET RevokedAt=@p1 WHERE SessionID=@p2 AND RevokedAt IS NULL`, now.UTC(), sessionID); err != nil {
		return fmt.Errorf("revoke logout refresh tokens: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,SessionID,Outcome,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "Logout", nik, sessionID, "Success", domain.RequestID(ctx)); err != nil {
		return fmt.Errorf("audit logout: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit logout: %w", err)
	}
	return nil
}

// ValidateAccess checks token, session and member status before updating
// inactivity expiry. No client-supplied member identity is used.
func (r *SessionRepository) ValidateAccess(ctx context.Context, digest [sha256.Size]byte, now time.Time) (_ domain.CurrentSession, resultErr error) {
	if r == nil || r.db == nil || now.IsZero() {
		return domain.CurrentSession{}, domain.ErrSessionInvalid
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return domain.CurrentSession{}, fmt.Errorf("begin session validation: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var session domain.CurrentSession
	var memberStatus int16
	var expired bool
	var revoked sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT s.NIK,CONVERT(varchar(36),s.SessionID),CONVERT(varchar(36),s.DeviceID),s.AccessTokenExpiresAt,s.RevokedAt,m.Status,
CASE WHEN s.AccessTokenExpiresAt<=@p2 OR s.RefreshExpiresAt<=@p2 THEN CAST(1 AS bit) ELSE CAST(0 AS bit) END
FROM dbo.tbl_account_session s WITH (UPDLOCK,HOLDLOCK)
JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK=s.NIK WHERE s.AccessTokenHash=@p1`, digest[:], now.UTC()).Scan(&session.NIK, &session.SessionID, &session.DeviceID, &session.AccessExpiresAt, &revoked, &memberStatus, &expired)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.CurrentSession{}, domain.ErrSessionInvalid
	}
	if err != nil {
		return domain.CurrentSession{}, fmt.Errorf("read current session: %w", err)
	}
	if memberStatus != 1 {
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1,RevokeReason='MemberInactive' WHERE NIK=@p2 AND RevokedAt IS NULL`, now.UTC(), session.NIK); err != nil {
			return domain.CurrentSession{}, fmt.Errorf("revoke inactive sessions: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "MemberInactive", session.NIK, "Failed", "Inactive", domain.RequestID(ctx)); err != nil {
			return domain.CurrentSession{}, fmt.Errorf("audit inactive member: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return domain.CurrentSession{}, fmt.Errorf("commit inactive revocation: %w", err)
		}
		return domain.CurrentSession{}, domain.ErrMemberInactive
	}
	if revoked.Valid || expired {
		return domain.CurrentSession{}, domain.ErrSessionInvalid
	}
	refreshExpiry := now.UTC().Add(30 * 24 * time.Hour)
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET LastActiveAt=@p1,RefreshExpiresAt=@p2 WHERE SessionID=@p3`, now.UTC(), refreshExpiry, session.SessionID); err != nil {
		return domain.CurrentSession{}, fmt.Errorf("update session activity: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_refresh_token SET ExpiresAt=@p1 WHERE SessionID=@p2 AND UsedAt IS NULL AND RevokedAt IS NULL`, refreshExpiry, session.SessionID); err != nil {
		return domain.CurrentSession{}, fmt.Errorf("update refresh inactivity: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return domain.CurrentSession{}, fmt.Errorf("commit session validation: %w", err)
	}
	session.AccessExpiresAt = sqlUTC(session.AccessExpiresAt)
	return session, nil
}

// RotateRefresh atomically detects reuse, validates membership and rotates tokens.
func (r *SessionRepository) RotateRefresh(ctx context.Context, previous [sha256.Size]byte, next domain.SessionTokenHashes, now time.Time) (resultErr error) {
	if r == nil || r.db == nil || next.RefreshID == "" || now.IsZero() || !next.AccessExpiresAt.After(now) || !next.RefreshExpiresAt.After(next.AccessExpiresAt) {
		return errors.New("invalid refresh arguments")
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("begin refresh transaction: %w", err)
	}
	defer rollbackOnExit(tx, &resultErr)
	var tokenID, sessionID, nik string
	var used, tokenRevoked, sessionRevoked sql.NullTime
	var memberStatus int16
	var expired bool
	err = tx.QueryRowContext(ctx, `SELECT CONVERT(varchar(36), t.RefreshTokenID), CONVERT(varchar(36), s.SessionID), s.NIK,
 t.UsedAt, t.RevokedAt, s.RevokedAt, m.Status,
 CASE WHEN t.ExpiresAt <= @p2 OR s.RefreshExpiresAt <= @p2 THEN CAST(1 AS bit) ELSE CAST(0 AS bit) END
FROM dbo.tbl_account_refresh_token t WITH (UPDLOCK, HOLDLOCK)
JOIN dbo.tbl_account_session s WITH (UPDLOCK, HOLDLOCK) ON s.SessionID = t.SessionID AND s.NIK = t.NIK
JOIN dbo.dbAnggota m WITH (HOLDLOCK) ON m.NIK = s.NIK
WHERE t.TokenHash = @p1`, previous[:], now.UTC()).Scan(&tokenID, &sessionID, &nik, &used, &tokenRevoked, &sessionRevoked, &memberStatus, &expired)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrSessionInvalid
	}
	if err != nil {
		return fmt.Errorf("read refresh session: %w", err)
	}
	if memberStatus != 1 {
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1, RevokeReason='MemberInactive' WHERE NIK=@p2 AND RevokedAt IS NULL`, now.UTC(), nik); err != nil {
			return fmt.Errorf("revoke inactive member sessions: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "MemberInactive", nik, "Failed", "Inactive", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit inactive member: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit inactive member revocation: %w", err)
		}
		return domain.ErrMemberInactive
	}
	if used.Valid {
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET RevokedAt=@p1, RevokeReason='RefreshReuse' WHERE SessionID=@p2 AND RevokedAt IS NULL`, now.UTC(), sessionID); err != nil {
			return fmt.Errorf("revoke reused refresh session: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_refresh_token SET RevokedAt=@p1 WHERE SessionID=@p2 AND RevokedAt IS NULL`, now.UTC(), sessionID); err != nil {
			return fmt.Errorf("revoke refresh tokens: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,SessionID,Outcome,FailureCategory,RequestID) VALUES (@p1,@p2,@p3,@p4,@p5,NULLIF(@p6,''))`, "RefreshReuse", nik, sessionID, "Failed", "TokenReuse", domain.RequestID(ctx)); err != nil {
			return fmt.Errorf("audit refresh reuse: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit refresh reuse: %w", err)
		}
		return domain.ErrSessionInvalid
	}
	if tokenRevoked.Valid || sessionRevoked.Valid || expired {
		return domain.ErrSessionInvalid
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_refresh_token SET UsedAt=@p1 WHERE RefreshTokenID=@p2`, now.UTC(), tokenID); err != nil {
		return fmt.Errorf("mark refresh token used: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE dbo.tbl_account_session SET AccessTokenHash=@p1, AccessTokenExpiresAt=@p2, LastActiveAt=@p3, RefreshExpiresAt=@p4 WHERE SessionID=@p5`, next.Access[:], next.AccessExpiresAt.UTC(), now.UTC(), next.RefreshExpiresAt.UTC(), sessionID); err != nil {
		return fmt.Errorf("rotate session access token: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_account_refresh_token (RefreshTokenID,SessionID,NIK,TokenHash,CreatedAt,ExpiresAt) VALUES (@p1,@p2,@p3,@p4,@p5,@p6)`, next.RefreshID, sessionID, nik, next.Refresh[:], now.UTC(), next.RefreshExpiresAt.UTC()); err != nil {
		return fmt.Errorf("store rotated refresh token: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO dbo.tbl_auth_audit_log (EventType,NIK,SessionID,Outcome,RequestID) VALUES (@p1,@p2,@p3,@p4,NULLIF(@p5,''))`, "RefreshRotated", nik, sessionID, "Success", domain.RequestID(ctx)); err != nil {
		return fmt.Errorf("audit refresh rotation: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit refresh rotation: %w", err)
	}
	return nil
}
