package postgres

import (
	"attendance-system-backend/internal/models"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DisciplineRepo struct {
	pool *pgxpool.Pool
}

func NewDisciplineRepo(pool *pgxpool.Pool) *DisciplineRepo {
	return &DisciplineRepo{pool: pool}
}

func (r *DisciplineRepo) List(ctx context.Context) ([]models.Discipline, error) {
	rows, err := r.pool.Query(ctx, "SELECT id, name FROM disciplines ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var disciplines []models.Discipline
	for rows.Next() {
		var d models.Discipline
		if err := rows.Scan(&d.ID, &d.Name); err != nil {
			return nil, err
		}
		disciplines = append(disciplines, d)
	}
	return disciplines, rows.Err()
}

func (r *DisciplineRepo) Create(ctx context.Context, d *models.Discipline) error {
	query := `INSERT INTO disciplines (name) VALUES ($1) RETURNING id`
	return r.pool.QueryRow(ctx, query, d.Name).Scan(&d.ID)
}

func (r *DisciplineRepo) Update(ctx context.Context, d *models.Discipline) error {
	query := `UPDATE disciplines SET name = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, d.Name, d.ID)
	return err
}

func (r *DisciplineRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM disciplines WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
