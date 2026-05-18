package rest

import (
	"attendance-system-backend/internal/config"
	"attendance-system-backend/internal/repository"
	"attendance-system-backend/internal/service"
	"attendance-system-backend/internal/transport/rest/middlewares"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(
	authService *service.AuthService,
	attendanceService *service.AttendanceService,
	scheduleService *service.ScheduleService,
	deviceService *service.DeviceService,
	sessionRepo repository.SessionRepository,
	cfg *config.Config,
) *chi.Mux {
	r := chi.NewRouter()

	// Глобальные middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middlewares.AuthMiddleware(cfg, sessionRepo))
	r.Use(middlewares.APMiddleware) // добавляет MAC в контекст

	// Инициализация хендлеров
	authHandler := NewAuthHandler(authService)
	attendanceHandler := NewAttendanceHandler(attendanceService) // нужно будет реализовать
	scheduleHandler := NewScheduleHandler(scheduleService)       // нужно будет реализовать
	deviceHandler := NewDeviceHandler(deviceService)             // нужно будет реализовать

	// Публичные маршруты
	r.Post("/api/auth/login", authHandler.Login)

	// Защищённые маршруты (требуют JWT)
	r.Group(func(r chi.Router) {
		r.Use(middlewares.AuthMiddleware(cfg, sessionRepo))
		r.Post("/api/auth/logout", authHandler.Logout)
		r.Get("/api/auth/me", authHandler.GetMe) // нужно реализовать

		// Студенческие
		r.Post("/api/attendance/mark", attendanceHandler.Mark)
		r.Get("/api/attendance/history", attendanceHandler.History)
		r.Get("/api/schedule/current", scheduleHandler.Current)
		r.Get("/api/schedule/date", scheduleHandler.ByDate)

		// Устройства
		r.Get("/api/devices", deviceHandler.List)
		r.Post("/api/devices/confirm/{id}", deviceHandler.Confirm) // только админ

		// Административные (импорт расписания)
		r.Post("/api/schedule/import", scheduleHandler.ImportICS)
	})

	return r
}
