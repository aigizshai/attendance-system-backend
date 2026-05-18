package service

import (
	"attendance-system-backend/internal/models"
	"attendance-system-backend/internal/repository"
	"attendance-system-backend/internal/utils"
	"context"
	"errors"
	"time"
)

type AttendanceService struct {
	attendanceRepo repository.AttendanceRepository
	scheduleRepo   repository.ScheduleRepository
	apRepo         repository.AccessPointRepository
}

func NewAttendanceService(
	attendanceRepo repository.AttendanceRepository,
	scheduleRepo repository.ScheduleRepository,
	apRepo repository.AccessPointRepository,
) *AttendanceService {
	return &AttendanceService{
		attendanceRepo: attendanceRepo,
		scheduleRepo:   scheduleRepo,
		apRepo:         apRepo,
	}
}

// MarkAttendance - отметка студента на паре
func (s *AttendanceService) MarkAttendance(ctx context.Context, studentID int, scheduleID int, apMAC string, ip string) error {
	// 1. Получить расписание
	schedule, err := s.scheduleRepo.GetByID(ctx, scheduleID)
	if err != nil {
		return errors.New("schedule not found")
	}

	// 2. Проверить время: можно отметиться от начала пары до +15 мин после окончания
	now := time.Now()
	if !utils.IsWithinMarkWindow(now, schedule.StartTime, schedule.EndTime) {
		return errors.New("marking allowed only during class or within 15 minutes after end")
	}

	// 3. Проверить точку доступа (если MAC передан)
	if apMAC != "" {
		ap, err := s.apRepo.GetByMAC(ctx, apMAC)
		if err != nil {
			return errors.New("unknown access point")
		}
		if ap.Room != schedule.Room {
			return errors.New("you must be in the classroom where the class is held")
		}
	} else {
		// В демо-режиме можно пропустить, но в реальной системе отказать
		// return errors.New("access point MAC missing")
	}

	// 4. Проверить, не отметился ли студент уже на это занятие
	existing, _ := s.attendanceRepo.GetByStudentAndSchedule(ctx, studentID, schedule.ID)
	if existing != nil {
		return errors.New("attendance already marked for this class")
	}

	// 5. Создать запись посещаемости
	att := &models.Attendance{
		StudentID:  studentID,
		ScheduleID: schedule.ID,
		Status:     models.StatusPresent,
		MarkedAt:   now,
		IPAddress:  &ip,
		APMAC:      &apMAC,
	}
	return s.attendanceRepo.Create(ctx, att)
}

// GetHistoryForStudent - получить историю посещений студента
func (s *AttendanceService) GetHistoryForStudent(ctx context.Context, studentID int, limit int) ([]models.Attendance, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.attendanceRepo.GetHistoryForStudent(ctx, studentID, limit)
}

// GetAttendanceBySchedule - список посещаемости для конкретного занятия (для преподавателя)
func (s *AttendanceService) GetAttendanceBySchedule(ctx context.Context, scheduleID int) ([]models.Attendance, error) {
	return s.attendanceRepo.GetByScheduleID(ctx, scheduleID)
}

// UpdateAttendanceStatus - изменить статус (опоздал/не явился)
func (s *AttendanceService) UpdateAttendanceStatus(ctx context.Context, attendanceID int, status models.AttendanceStatus) error {
	return s.attendanceRepo.UpdateStatus(ctx, attendanceID, status)
}
