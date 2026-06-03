package postgres

import (
	"attendance-system-backend/internal/models"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ScheduleRepo struct {
	pool *pgxpool.Pool
}

func NewScheduleRepo(pool *pgxpool.Pool) *ScheduleRepo {
	return &ScheduleRepo{pool: pool}
}

func (r *ScheduleRepo) Create(ctx context.Context, sch *models.Schedule) error {
	query := `INSERT INTO schedule (group_id, discipline_id, teacher_name, room, date, start_time, end_time)
	          VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	err := r.pool.QueryRow(ctx, query, sch.GroupID, sch.DisciplineID, sch.TeacherName, sch.Room,
		sch.Date, sch.StartTime, sch.EndTime).Scan(&sch.ID)
	return err
}

func (r *ScheduleRepo) Update(ctx context.Context, sch *models.Schedule) error {
	query := `UPDATE schedule SET group_id=$1, discipline_id=$2, teacher_name=$3, room=$4, date=$5, start_time=$6, end_time=$7
	          WHERE id=$8`
	_, err := r.pool.Exec(ctx, query, sch.GroupID, sch.DisciplineID, sch.TeacherName, sch.Room,
		sch.Date, sch.StartTime, sch.EndTime, sch.ID)
	return err
}

func (r *ScheduleRepo) GetByID(ctx context.Context, id int) (*models.Schedule, error) {
	query := `SELECT id, group_id, discipline_id, teacher_name, room, date, start_time, end_time
	          FROM schedule WHERE id = $1`
	var sch models.Schedule
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&sch.ID, &sch.GroupID, &sch.DisciplineID, &sch.TeacherName,
		&sch.Room, &sch.Date, &sch.StartTime, &sch.EndTime)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("schedule not found")
	}
	return &sch, err
}

func (r *ScheduleRepo) GetCurrentForGroup(ctx context.Context, groupID int, now time.Time) (*models.Schedule, error) {
	// Ищем занятие, где текущее время между start_time и end_time (с учётом 15 минут после окончания)
	query := `SELECT id, group_id, discipline_id, teacher_name, room, date, start_time, end_time
	          FROM schedule
	          WHERE group_id = $1 AND date = $2::date
	            AND start_time <= $3 AND end_time + INTERVAL '15 minutes' >= $3
	          LIMIT 1`
	var sch models.Schedule
	err := r.pool.QueryRow(ctx, query, groupID, now, now).Scan(
		&sch.ID, &sch.GroupID, &sch.DisciplineID, &sch.TeacherName,
		&sch.Room, &sch.Date, &sch.StartTime, &sch.EndTime)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &sch, err
}

func (r *ScheduleRepo) GetByDateRange(ctx context.Context, groupID int, from, to time.Time) ([]models.Schedule, error) {
	query := `SELECT id, group_id, discipline_id, teacher_name, room, date, start_time, end_time
	          FROM schedule WHERE group_id = $1 AND date BETWEEN $2 AND $3
	          ORDER BY start_time`
	rows, err := r.pool.Query(ctx, query, groupID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var schedules []models.Schedule
	for rows.Next() {
		var s models.Schedule
		if err := rows.Scan(&s.ID, &s.GroupID, &s.DisciplineID, &s.TeacherName, &s.Room, &s.Date, &s.StartTime, &s.EndTime); err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *ScheduleRepo) DeleteByDateRange(ctx context.Context, groupID int, from, to time.Time) error {
	query := `DELETE FROM schedule WHERE group_id = $1 AND date BETWEEN $2 AND $3`
	_, err := r.pool.Exec(ctx, query, groupID, from, to)
	return err
}

// Upsert - обновляет, если существует (по group_id, discipline_id, date, start_time), иначе вставляет
func (r *ScheduleRepo) Upsert(ctx context.Context, sch *models.Schedule) error {
	query := `
		INSERT INTO schedule (group_id, discipline_id, teacher_name, room, date, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (group_id, discipline_id, date, start_time) DO UPDATE SET
			teacher_name = EXCLUDED.teacher_name,
			room = EXCLUDED.room,
			end_time = EXCLUDED.end_time
		RETURNING id`
	err := r.pool.QueryRow(ctx, query, sch.GroupID, sch.DisciplineID, sch.TeacherName, sch.Room,
		sch.Date, sch.StartTime, sch.EndTime).Scan(&sch.ID)
	return err
}

func (r *ScheduleRepo) GetSchedulesByTeacher(ctx context.Context, teacherID int, from, to time.Time) ([]models.Schedule, error) {
	query := `SELECT id, group_id, discipline_id, teacher_name, room, date, start_time, end_time
              FROM schedule
              WHERE teacher_id = $1 AND date BETWEEN $2 AND $3
              ORDER BY start_time`
	rows, err := r.pool.Query(ctx, query, teacherID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var schedules []models.Schedule
	for rows.Next() {
		var s models.Schedule
		err := rows.Scan(&s.ID, &s.GroupID, &s.DisciplineID, &s.TeacherName, &s.Room, &s.Date, &s.StartTime, &s.EndTime)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *ScheduleRepo) GetSchedulesByGroup(ctx context.Context, groupID int, from, to time.Time) ([]models.Schedule, error) {
	query := `SELECT id, group_id, discipline_id, teacher_name, room, date, start_time, end_time
              FROM schedule
              WHERE group_id = $1 AND date BETWEEN $2 AND $3
              ORDER BY start_time`
	rows, err := r.pool.Query(ctx, query, groupID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var schedules []models.Schedule
	for rows.Next() {
		var s models.Schedule
		err := rows.Scan(&s.ID, &s.GroupID, &s.DisciplineID, &s.TeacherName, &s.Room, &s.Date, &s.StartTime, &s.EndTime)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}
func (r *ScheduleRepo) GetFiltered(ctx context.Context, groupID int, from, to time.Time) ([]models.Schedule, error) {
	query := `SELECT id, group_id, discipline_id, teacher_name, room, date, start_time, end_time
              FROM schedule WHERE ($1 = 0 OR group_id = $1)
              AND ($2::date IS NULL OR date >= $2)
              AND ($3::date IS NULL OR date <= $3)
              ORDER BY start_time`
	rows, err := r.pool.Query(ctx, query, groupID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var schedules []models.Schedule
	for rows.Next() {
		var s models.Schedule
		if err := rows.Scan(&s.ID, &s.GroupID, &s.DisciplineID, &s.TeacherName, &s.Room, &s.Date, &s.StartTime, &s.EndTime); err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *ScheduleRepo) UpdatePartial(ctx context.Context, id int, updates map[string]interface{}) error {
	// Для простоты – обновление всех полей через структуру; в реальном проекте лучше динамический запрос
	// Пока реализуем базовое обновление через отдельные методы или просто вернём ошибку
	return errors.New("not implemented")
}

func (r *ScheduleRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM schedule WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
