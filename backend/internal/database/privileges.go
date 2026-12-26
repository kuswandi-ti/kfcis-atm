package database

import (
	"context"
	"database/sql"
	"errors"
)

var ErrAdministrativePrincipal = errors.New("application database principal is administrative")

// RequireNonAdmin refuses an application connection with administrative roles
// or indeterminate role membership. It does not change database permissions.
func RequireNonAdmin(ctx context.Context, db *sql.DB) error {
	if ctx == nil || db == nil {
		return errors.New("database privilege check unavailable")
	}
	var sysadmin, owner sql.NullInt64
	if err := db.QueryRowContext(ctx, `SELECT IS_SRVROLEMEMBER('sysadmin'), IS_MEMBER('db_owner')`).Scan(&sysadmin, &owner); err != nil {
		return errors.New("database privilege check unavailable")
	}
	if !sysadmin.Valid || !owner.Valid {
		return errors.New("database privilege check unavailable")
	}
	if sysadmin.Int64 != 0 || owner.Int64 != 0 {
		return ErrAdministrativePrincipal
	}
	return nil
}
