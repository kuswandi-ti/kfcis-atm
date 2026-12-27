package repository

import (
	"database/sql"
	"errors"
	"fmt"
)

// rollbackOnExit preserves rollback failures without hiding the primary error.
func rollbackOnExit(tx interface{ Rollback() error }, resultErr *error) {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		*resultErr = errors.Join(*resultErr, fmt.Errorf("rollback transaction: %w", err))
	}
}
