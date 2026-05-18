package postgres

import (
	"attendance-system-backend/internal/models"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AttendanceRepo struct {
	pool *pgxpool.Pool
}

func NewAttendanceRepo(pool *pgxpool.Pool) *AttendanceRepo {
	return &AttendanceRepo{pool: pool}
}

func (r *AttendanceRepo) Create(ctx context.Context, att *models.Attendance) error {
	query := `INSERT INTO attendance (student_id, schedule_id, status, marked_at, ip_address, ap_mac)
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	return r.pool.QueryRow(ctx, query, att.StudentID, att.ScheduleID, att.Status, att.MarkedAt,
		att.IPAddress, att.APMAC).Scan(&att.ID)
}

func (r *AttendanceRepo) GetByStudentAndSchedule(ctx context.Context, studentID, scheduleID int) (*models.Attendance, error) {
	query := `SELECT id, student_id, schedule_id, status, marked_at, ip_address, ap_mac
	          FROM attendance WHERE student_id = $1 AND schedule_id = $2`
	var att models.Attendance
	err := r.pool.QueryRow(ctx, query, studentID, scheduleID).Scan(
		&att.ID, &att.StudentID, &att.ScheduleID, &att.Status, &att.MarkedAt, &att.IPAddress, &att.APMAC)
	if err != nil {
		return nil, err
	}
	return &att, nil
}

func (r *AttendanceRepo) GetHistoryForStudent(ctx context.Context, studentID int, limit int) ([]models.Attendance, error) {
	query := `SELECT id, student_id, schedule_id, status, marked_at, ip_address, ap_mac
	          FROM attendance WHERE student_id = $1 ORDER BY marked_at DESC LIMIT $2`
	rows, err := r.pool.Query(ctx, query, studentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Attendance
	for rows.Next() {
		var a models.Attendance
		if err := rows.Scan(&a.ID, &a.StudentID, &a.ScheduleID, &a.Status, &a.MarkedAt, &a.IPAddress, &a.APMAC); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *AttendanceRepo) GetByScheduleID(ctx context.Context, scheduleID int) ([]models.Attendance, error) {
	query := `SELECT id, student_id, schedule_id, status, marked_at, ip_address, ap_mac
	          FROM attendance WHERE schedule_id = $1`
	rows, err := r.pool.Query(ctx, query, scheduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Attendance
	for rows.Next() {
		var a models.Attendance
		if err := rows.Scan(&a.ID, &a.StudentID, &a.ScheduleID, &a.Status, &a.MarkedAt, &a.IPAddress, &a.APMAC); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *AttendanceRepo) UpdateStatus(ctx context.Context, id int, status models.AttendanceStatus) error {
	query := `UPDATE attendance SET status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}
