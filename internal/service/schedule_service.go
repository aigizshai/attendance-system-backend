package service

import (
	"attendance-system-backend/internal/models"
	"attendance-system-backend/internal/repository"
	"attendance-system-backend/internal/utils"
	"context"
	"errors"
	"time"
)

type ScheduleService struct {
	scheduleRepo repository.ScheduleRepository
	importRepo   repository.ImportRepository
	userRepo     repository.UserRepository
}

func NewScheduleService(
	scheduleRepo repository.ScheduleRepository,
	importRepo repository.ImportRepository,
	userRepo repository.UserRepository,
) *ScheduleService {
	return &ScheduleService{
		scheduleRepo: scheduleRepo,
		importRepo:   importRepo,
		userRepo:     userRepo,
	}
}

// GetCurrentScheduleForStudent - текущее занятие для студента (с учётом окна)
func (s *ScheduleService) GetCurrentScheduleForStudent(ctx context.Context, studentID int) (*models.Schedule, error) {
	student, err := s.userRepo.GetStudentByUserID(ctx, studentID)
	if err != nil || student == nil {
		return nil, errors.New("student not found")
	}
	now := time.Now()
	return s.scheduleRepo.GetCurrentForGroup(ctx, student.GroupID, now)
}

// GetScheduleByDate - расписание группы на дату
func (s *ScheduleService) GetScheduleByDate(ctx context.Context, studentID int, date time.Time) ([]models.Schedule, error) {
	student, err := s.userRepo.GetStudentByUserID(ctx, studentID)
	if err != nil || student == nil {
		return nil, errors.New("student not found")
	}
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)
	return s.scheduleRepo.GetByDateRange(ctx, student.GroupID, startOfDay, endOfDay)
}

// ImportICS - загружает и парсит .ics файл, сохраняет расписание
func (s *ScheduleService) ImportICS(ctx context.Context, userID int, groupID int, filename string, fileContent []byte) (int, error) {
	// Парсим .ics
	events, err := utils.ParseICSBytes(fileContent) // реализуем позже
	if err != nil {
		s.logImport(ctx, userID, filename, 0, "failed")
		return 0, err
	}

	// Получить или создать дисциплины, сохранить schedule
	affected := 0
	for _, event := range events {
		// Здесь нужно: найти discipline по названию или создать
		// Пока заглушка: создаём schedule с discipline_id = 1
		sch := &models.Schedule{
			GroupID:      groupID,
			DisciplineID: 1,                  // временно
			TeacherName:  &event.Description, // можно вытащить лектора
			Room:         event.Location,
			Date:         event.Start,
			StartTime:    event.Start,
			EndTime:      event.End,
		}
		if err := s.scheduleRepo.Upsert(ctx, sch); err != nil {
			continue
		}
		affected++
	}
	s.logImport(ctx, userID, filename, affected, "success")
	return affected, nil
}

func (s *ScheduleService) logImport(ctx context.Context, userID int, filename string, affected int, status string) {
	imp := &models.ScheduleImport{
		UploadedBy:      userID,
		Filename:        filename,
		ImportDate:      time.Now(),
		RecordsAffected: affected,
		Status:          status,
	}
	_ = s.importRepo.CreateLog(ctx, imp)
}
