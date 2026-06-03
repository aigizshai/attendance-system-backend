package repository

import (
	"attendance-system-backend/internal/models" // замените yourmodule на реальное имя модуля
	"context"
	"time"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByID(ctx context.Context, id int) (*models.User, error)
	GetStudentByUserID(ctx context.Context, userID int) (*models.Student, error)
	GetTeacherByUserID(ctx context.Context, userID int) (*models.Teacher, error)
	GetStudentsByGroup(ctx context.Context, groupID int) ([]models.StudentWithUser, error)
	GetGroupByID(ctx context.Context, id int) (*models.Group, error)
	GetStudentWithUserByID(ctx context.Context, studentID int) (*models.StudentWithUser, error)
	ListGroups(ctx context.Context) ([]models.Group, error)
	CreateStudent(ctx context.Context, s *models.Student) error
	CreateTeacher(ctx context.Context, t *models.Teacher) error
}

type DeviceRepository interface {
	Create(ctx context.Context, device *models.Device) error
	GetByUserAndFingerprint(ctx context.Context, userID int, fingerprintHash string) (*models.Device, error)
	CountUnconfirmedActive(ctx context.Context, userID int, activeDays int) (int, error)
	ListByUser(ctx context.Context, userID int) ([]models.Device, error)
	UpdateConfirmed(ctx context.Context, deviceID int, confirmed bool) error
	UpdateLastSeen(ctx context.Context, deviceID int) error
	ListAll(ctx context.Context) ([]models.Device, error)
	DeleteByID(ctx context.Context, id int) error
}

type LoginHistoryRepository interface {
	Create(ctx context.Context, entry *models.LoginHistory) error
	CountSuccessLoginsLast24h(ctx context.Context, userID int) (int, error)
}

type SessionRepository interface {
	Create(ctx context.Context, session *models.Session) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error)
	Invalidate(ctx context.Context, sessionID int) error
	InvalidateAllUserSessions(ctx context.Context, userID int) error
}

type ScheduleRepository interface {
	Create(ctx context.Context, sch *models.Schedule) error
	Update(ctx context.Context, sch *models.Schedule) error
	GetByID(ctx context.Context, id int) (*models.Schedule, error)
	GetCurrentForGroup(ctx context.Context, groupID int, now time.Time) (*models.Schedule, error)
	GetByDateRange(ctx context.Context, groupID int, from, to time.Time) ([]models.Schedule, error)
	DeleteByDateRange(ctx context.Context, groupID int, from, to time.Time) error
	Upsert(ctx context.Context, sch *models.Schedule) error // создание или обновление
	GetSchedulesByTeacher(ctx context.Context, teacherID int, from, to time.Time) ([]models.Schedule, error)
	GetSchedulesByGroup(ctx context.Context, groupID int, from, to time.Time) ([]models.Schedule, error)
	GetFiltered(ctx context.Context, groupID int, from, to time.Time) ([]models.Schedule, error)
	UpdatePartial(ctx context.Context, id int, updates map[string]interface{}) error
	Delete(ctx context.Context, id int) error
}

type AttendanceRepository interface {
	Create(ctx context.Context, att *models.Attendance) error
	GetByStudentAndSchedule(ctx context.Context, studentID, scheduleID int) (*models.Attendance, error)
	GetHistoryForStudent(ctx context.Context, studentID int, limit int) ([]models.Attendance, error)
	GetByScheduleID(ctx context.Context, scheduleID int) ([]models.Attendance, error)
	UpdateStatus(ctx context.Context, id int, status models.AttendanceStatus) error
}

type AccessPointRepository interface {
	GetByMAC(ctx context.Context, mac string) (*models.AccessPoint, error)
	Create(ctx context.Context, ap *models.AccessPoint) error
	List(ctx context.Context) ([]models.AccessPoint, error)
	Update(ctx context.Context, ap *models.AccessPoint) error
	Delete(ctx context.Context, id int) error
}

type ImportRepository interface {
	CreateLog(ctx context.Context, imp *models.ScheduleImport) error
}

type DisciplineRepository interface {
	List(ctx context.Context) ([]models.Discipline, error)
	Create(ctx context.Context, d *models.Discipline) error
	Update(ctx context.Context, d *models.Discipline) error
	Delete(ctx context.Context, id int) error
}
