package repository

import (
	"context"
	"database/sql"
)

type RetentionRepository interface {
	DropOldPartions(ctx context.Context, retentionDays int) (int64, error)
}

type retentionRepository struct {
	db *sql.DB
}

func NewRetentionRepository(db *sql.DB) RetentionRepository {
	return &retentionRepository{db: db}
}

func (r *retentionRepository) DropOldPartions(ctx context.Context, retentionDays int) (int64, error) {
	// ref logs_YYYY_MM
	// ลบ logs ที่เก่ากว่า retentionDays วัน
	query := `DELETE FROM logs WHERE timestamp < NOW() - ($1::int * INTERVAL '1 day')`

	result, err := r.db.ExecContext(ctx, query, retentionDays)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}
