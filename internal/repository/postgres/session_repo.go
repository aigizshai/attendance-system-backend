package postgres

import (
	"attendance-system-backend/internal/models"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepo struct {
	pool *pgxpool.Pool
}

func NewSessionRepo(pool *pgxpool.Pool) *SessionRepo {
	return &SessionRepo{pool: pool}
}

func (r *SessionRepo) Create(ctx context.Context, session *models.Session) error {
	query := `INSERT INTO sessions (user_id, token_hash, fingerprint_hash, created_at, expires_at, active)
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	err := r.pool.QueryRow(ctx, query, session.UserID, session.TokenHash, session.FingerprintHash,
		session.CreatedAt, session.ExpiresAt, session.Active).Scan(&session.ID)
	return err
}

func (r *SessionRepo) GetByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error) {
	query := `SELECT id, user_id, token_hash, fingerprint_hash, created_at, expires_at, active
	          FROM sessions WHERE token_hash = $1`
	var s models.Session
	err := r.pool.QueryRow(ctx, query, tokenHash).Scan(
		&s.ID, &s.UserID, &s.TokenHash, &s.FingerprintHash, &s.CreatedAt, &s.ExpiresAt, &s.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("session not found")
	}
	return &s, err
}

func (r *SessionRepo) Invalidate(ctx context.Context, sessionID int) error {
	query := `UPDATE sessions SET active = false WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, sessionID)
	return err
}

func (r *SessionRepo) InvalidateAllUserSessions(ctx context.Context, userID int) error {
	query := `UPDATE sessions SET active = false WHERE user_id = $1 AND active = true`
	_, err := r.pool.Exec(ctx, query, userID)
	return err
}
