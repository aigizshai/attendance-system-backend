package postgres

import (
	"attendance-system-backend/internal/models"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DeviceRepo struct {
	pool *pgxpool.Pool
}

func NewDeviceRepo(pool *pgxpool.Pool) *DeviceRepo {
	return &DeviceRepo{pool: pool}
}

func (r *DeviceRepo) Create(ctx context.Context, device *models.Device) error {
	query := `INSERT INTO devices (user_id, fingerprint_hash, device_type, first_seen, last_seen, confirmed)
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	return r.pool.QueryRow(ctx, query, device.UserID, device.FingerprintHash, device.DeviceType,
		device.FirstSeen, device.LastSeen, device.Confirmed).Scan(&device.ID)
}

func (r *DeviceRepo) GetByUserAndFingerprint(ctx context.Context, userID int, fingerprintHash string) (*models.Device, error) {
	query := `SELECT id, user_id, fingerprint_hash, device_type, first_seen, last_seen, confirmed
	          FROM devices WHERE user_id = $1 AND fingerprint_hash = $2`
	var d models.Device
	err := r.pool.QueryRow(ctx, query, userID, fingerprintHash).Scan(
		&d.ID, &d.UserID, &d.FingerprintHash, &d.DeviceType, &d.FirstSeen, &d.LastSeen, &d.Confirmed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return &d, err
}

func (r *DeviceRepo) CountUnconfirmedActive(ctx context.Context, userID int, activeDays int) (int, error) {
	cutoff := time.Now().AddDate(0, 0, -activeDays)
	query := `SELECT COUNT(*) FROM devices WHERE user_id = $1 AND confirmed = false AND last_seen > $2`
	var count int
	err := r.pool.QueryRow(ctx, query, userID, cutoff).Scan(&count)
	return count, err
}

func (r *DeviceRepo) ListByUser(ctx context.Context, userID int) ([]models.Device, error) {
	query := `SELECT id, user_id, fingerprint_hash, device_type, first_seen, last_seen, confirmed
	          FROM devices WHERE user_id = $1 ORDER BY first_seen DESC`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var devices []models.Device
	for rows.Next() {
		var d models.Device
		if err := rows.Scan(&d.ID, &d.UserID, &d.FingerprintHash, &d.DeviceType, &d.FirstSeen, &d.LastSeen, &d.Confirmed); err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (r *DeviceRepo) UpdateConfirmed(ctx context.Context, deviceID int, confirmed bool) error {
	query := `UPDATE devices SET confirmed = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, confirmed, deviceID)
	return err
}

func (r *DeviceRepo) UpdateLastSeen(ctx context.Context, deviceID int) error {
	query := `UPDATE devices SET last_seen = NOW() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, deviceID)
	return err
}
func (r *DeviceRepo) ListAll(ctx context.Context) ([]models.Device, error) {
	query := `SELECT id, user_id, fingerprint_hash, device_type, first_seen, last_seen, confirmed
              FROM devices ORDER BY user_id, first_seen DESC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var devices []models.Device
	for rows.Next() {
		var d models.Device
		if err := rows.Scan(&d.ID, &d.UserID, &d.FingerprintHash, &d.DeviceType, &d.FirstSeen, &d.LastSeen, &d.Confirmed); err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (r *DeviceRepo) DeleteByID(ctx context.Context, id int) error {
	query := `DELETE FROM devices WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
