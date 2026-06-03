package service

import (
	"attendance-system-backend/internal/models"
	"attendance-system-backend/internal/repository"
	"context"
	"time"
)

type TeacherService struct {
	scheduleRepo   repository.ScheduleRepository
	userRepo       repository.UserRepository
	attendanceRepo repository.AttendanceRepository
}

func NewTeacherService(
	scheduleRepo repository.ScheduleRepository,
	userRepo repository.UserRepository,
	attendanceRepo repository.AttendanceRepository,
) *TeacherService {
	return &TeacherService{
		scheduleRepo:   scheduleRepo,
		userRepo:       userRepo,
		attendanceRepo: attendanceRepo,
	}
}

func (s *TeacherService) GetTeacherGroups(ctx context.Context, teacherID int) ([]models.Group, error) {
	from := time.Now().AddDate(0, -6, 0)
	to := time.Now().AddDate(0, 6, 0)
	schedules, err := s.scheduleRepo.GetSchedulesByTeacher(ctx, teacherID, from, to)
	if err != nil {
		return nil, err
	}
	groupMap := make(map[int]bool)
	for _, sch := range schedules {
		groupMap[sch.GroupID] = true
	}
	groups := make([]models.Group, 0, len(groupMap))
	for groupID := range groupMap {
		group, err := s.userRepo.GetGroupByID(ctx, groupID)
		if err != nil {
			continue
		}
		groups = append(groups, *group)
	}
	return groups, nil
}

func (s *TeacherService) GetGroupStudents(ctx context.Context, groupID int) ([]models.StudentWithUser, error) {
	return s.userRepo.GetStudentsByGroup(ctx, groupID)
}

func (s *TeacherService) GetGroupSchedules(ctx context.Context, groupID int, from, to time.Time) ([]models.Schedule, error) {
	return s.scheduleRepo.GetSchedulesByGroup(ctx, groupID, from, to)
}

func (s *TeacherService) GetAttendanceBySchedule(ctx context.Context, scheduleID int) ([]models.AttendanceWithStudent, error) {
	attendanceList, err := s.attendanceRepo.GetByScheduleID(ctx, scheduleID)
	if err != nil {
		return nil, err
	}
	result := make([]models.AttendanceWithStudent, 0, len(attendanceList))
	for _, att := range attendanceList {
		student, err := s.userRepo.GetStudentWithUserByID(ctx, att.StudentID)
		if err != nil {
			continue
		}
		result = append(result, models.AttendanceWithStudent{
			Attendance:      att,
			StudentFullName: student.FullName,
			StudentCard:     student.StudentCard,
		})
	}
	return result, nil
}

func (s *TeacherService) UpdateAttendanceStatus(ctx context.Context, attendanceID int, status models.AttendanceStatus) error {
	return s.attendanceRepo.UpdateStatus(ctx, attendanceID, status)
}
