package postgres

import (
	"attendance-system-backend/internal/models"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) Create(ctx context.Context, user *models.User) error {
	query := `INSERT INTO users (email, password_hash, full_name, role) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	err := r.pool.QueryRow(ctx, query, user.Email, user.PasswordHash, user.FullName, user.Role).Scan(&user.ID, &user.CreatedAt)
	return err
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, email, password_hash, full_name, role, created_at FROM users WHERE email = $1`
	var user models.User
	err := r.pool.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FullName, &user.Role, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("user not found")
	}
	return &user, err
}

func (r *UserRepo) GetByID(ctx context.Context, id int) (*models.User, error) {
	query := `SELECT id, email, password_hash, full_name, role, created_at FROM users WHERE id = $1`
	var user models.User
	err := r.pool.QueryRow(ctx, query, id).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FullName, &user.Role, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("user not found")
	}
	return &user, err
}

func (r *UserRepo) GetStudentByUserID(ctx context.Context, userID int) (*models.Student, error) {
	query := `SELECT id, student_card, group_id, enrollment_year FROM students WHERE id = $1`
	var s models.Student
	err := r.pool.QueryRow(ctx, query, userID).Scan(&s.ID, &s.StudentCard, &s.GroupID, &s.EnrollmentYear)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &s, err
}

func (r *UserRepo) GetTeacherByUserID(ctx context.Context, userID int) (*models.Teacher, error) {
	query := `SELECT id, department FROM teachers WHERE id = $1`
	var t models.Teacher
	err := r.pool.QueryRow(ctx, query, userID).Scan(&t.ID, &t.Department)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &t, err
}
