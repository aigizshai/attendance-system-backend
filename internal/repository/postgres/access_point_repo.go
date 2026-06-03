package postgres

import (
	"attendance-system-backend/internal/models"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccessPointRepo struct {
	pool *pgxpool.Pool
}

func NewAccessPointRepo(pool *pgxpool.Pool) *AccessPointRepo {
	return &AccessPointRepo{pool: pool}
}

func (r *AccessPointRepo) GetByMAC(ctx context.Context, mac string) (*models.AccessPoint, error) {
	query := `SELECT id, mac_address, room, building, description FROM access_points WHERE mac_address = $1`
	var ap models.AccessPoint
	err := r.pool.QueryRow(ctx, query, mac).Scan(&ap.ID, &ap.MACAddress, &ap.Room, &ap.Building, &ap.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("access point not found")
	}
	return &ap, err
}

func (r *AccessPointRepo) Create(ctx context.Context, ap *models.AccessPoint) error {
	query := `INSERT INTO access_points (mac_address, room, building, description) VALUES ($1, $2, $3, $4) RETURNING id`
	return r.pool.QueryRow(ctx, query, ap.MACAddress, ap.Room, ap.Building, ap.Description).Scan(&ap.ID)
}

func (r *AccessPointRepo) List(ctx context.Context) ([]models.AccessPoint, error) {
	query := `SELECT id, mac_address, room, building, description FROM access_points ORDER BY room`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var points []models.AccessPoint
	for rows.Next() {
		var ap models.AccessPoint
		if err := rows.Scan(&ap.ID, &ap.MACAddress, &ap.Room, &ap.Building, &ap.Description); err != nil {
			return nil, err
		}
		points = append(points, ap)
	}
	return points, rows.Err()
}

func (r *AccessPointRepo) Update(ctx context.Context, ap *models.AccessPoint) error {
	query := `UPDATE access_points SET mac_address=$1, room=$2, building=$3, description=$4 WHERE id=$5`
	_, err := r.pool.Exec(ctx, query, ap.MACAddress, ap.Room, ap.Building, ap.Description, ap.ID)
	return err
}

func (r *AccessPointRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM access_points WHERE id=$1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
