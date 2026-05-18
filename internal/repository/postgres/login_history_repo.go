package postgres

import (
	"attendance-system-backend/internal/models"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LoginHistoryRepo struct {
	pool *pgxpool.Pool
}

func NewLoginHistoryRepo(pool *pgxpool.Pool) *LoginHistoryRepo {
	return &LoginHistoryRepo{pool: pool}
}

func (r *LoginHistoryRepo) Create(ctx context.Context, entry *models.LoginHistory) error {
	query := `INSERT INTO login_history (user_id, fingerprint_hash, login_time, ip_address, success)
	          VALUES ($1, $2, $3, $4, $5) RETURNING id`
	return r.pool.QueryRow(ctx, query, entry.UserID, entry.FingerprintHash, entry.LoginTime, entry.IPAddress, entry.Success).Scan(&entry.ID)
}

func (r *LoginHistoryRepo) CountSuccessLoginsLast24h(ctx context.Context, userID int) (int, error) {
	query := `SELECT COUNT(*) FROM login_history 
	          WHERE user_id = $1 AND success = true AND login_time > NOW() - INTERVAL '24 hours'`
	var count int
	err := r.pool.QueryRow(ctx, query, userID).Scan(&count)
	return count, err
}
