package postgres

import (
	"attendance-system-backend/internal/models"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ImportRepo struct {
	pool *pgxpool.Pool
}

func NewImportRepo(pool *pgxpool.Pool) *ImportRepo {
	return &ImportRepo{pool: pool}
}

func (r *ImportRepo) CreateLog(ctx context.Context, imp *models.ScheduleImport) error {
	query := `INSERT INTO schedule_imports (uploaded_by, filename, import_date, records_affected, status)
	          VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err := r.pool.QueryRow(ctx, query, imp.UploadedBy, imp.Filename, imp.ImportDate, imp.RecordsAffected, imp.Status).Scan(&imp.ID)
	return err
}
