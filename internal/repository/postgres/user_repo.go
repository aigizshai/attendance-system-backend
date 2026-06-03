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

func (r *UserRepo) GetStudentsByGroup(ctx context.Context, groupID int) ([]models.StudentWithUser, error) {
	query := `SELECT s.id, s.student_card, s.group_id, s.enrollment_year, u.full_name, u.email
              FROM students s
              JOIN users u ON s.id = u.id
              WHERE s.group_id = $1`
	rows, err := r.pool.Query(ctx, query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var students []models.StudentWithUser
	for rows.Next() {
		var swu models.StudentWithUser
		err := rows.Scan(&swu.ID, &swu.StudentCard, &swu.GroupID, &swu.EnrollmentYear, &swu.FullName, &swu.Email)
		if err != nil {
			return nil, err
		}
		students = append(students, swu)
	}
	return students, rows.Err()
}

func (r *UserRepo) GetGroupByID(ctx context.Context, id int) (*models.Group, error) {
	query := `SELECT id, name, specialization FROM groups WHERE id = $1`
	var g models.Group
	err := r.pool.QueryRow(ctx, query, id).Scan(&g.ID, &g.Name, &g.Specialization)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *UserRepo) GetStudentWithUserByID(ctx context.Context, studentID int) (*models.StudentWithUser, error) {
	query := `SELECT s.id, s.student_card, s.group_id, s.enrollment_year, u.full_name, u.email
              FROM students s
              JOIN users u ON s.id = u.id
              WHERE s.id = $1`
	var swu models.StudentWithUser
	err := r.pool.QueryRow(ctx, query, studentID).Scan(&swu.ID, &swu.StudentCard, &swu.GroupID, &swu.EnrollmentYear, &swu.FullName, &swu.Email)
	if err != nil {
		return nil, err
	}
	return &swu, nil
}
func (r *UserRepo) ListGroups(ctx context.Context) ([]models.Group, error) {
	query := `SELECT id, name, specialization FROM groups ORDER BY name`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var groups []models.Group
	for rows.Next() {
		var g models.Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Specialization); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

func (r *UserRepo) CreateStudent(ctx context.Context, s *models.Student) error {
	query := `INSERT INTO students (id, student_card, group_id, enrollment_year) VALUES ($1, $2, $3, $4)`
	_, err := r.pool.Exec(ctx, query, s.ID, s.StudentCard, s.GroupID, s.EnrollmentYear)
	return err
}

func (r *UserRepo) CreateTeacher(ctx context.Context, t *models.Teacher) error {
	query := `INSERT INTO teachers (id, department) VALUES ($1, $2)`
	_, err := r.pool.Exec(ctx, query, t.ID, t.Department)
	return err
}
