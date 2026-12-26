package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

// ServiceHoursRepository reads the current schedule without caching it.
type ServiceHoursRepository struct{ db *sql.DB }

func NewServiceHoursRepository(db *sql.DB) (*ServiceHoursRepository, error) {
	if db == nil {
		return nil, errors.New("service hours repository requires a database handle")
	}
	return &ServiceHoursRepository{db: db}, nil
}

// ReadSchedule returns the configured rows; database errors remain errors.
func (r *ServiceHoursRepository) ReadSchedule(ctx context.Context) (_ []domain.ServiceHoursRow, resultErr error) {
	const query = `SELECT hari,
DATEPART(hour, jam_buka) * 3600 + DATEPART(minute, jam_buka) * 60 + DATEPART(second, jam_buka),
DATEPART(hour, jam_tutup) * 3600 + DATEPART(minute, jam_tutup) * 60 + DATEPART(second, jam_tutup)
FROM dbo.tbl_service_hours;`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("read service hours: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close service hours rows: %w", err))
		}
	}()
	var result []domain.ServiceHoursRow
	for rows.Next() {
		var row domain.ServiceHoursRow
		if err := rows.Scan(&row.Day, &row.OpenSeconds, &row.CloseSeconds); err != nil {
			return nil, fmt.Errorf("scan service hours: %w", err)
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service hours: %w", err)
	}
	return result, nil
}
