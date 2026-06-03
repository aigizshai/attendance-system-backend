package rest

import (
	"attendance-system-backend/internal/config"
	"attendance-system-backend/internal/repository"
	"attendance-system-backend/internal/service"
	"attendance-system-backend/internal/transport/rest/middlewares"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewRouter(
	authService *service.AuthService,
	attendanceService *service.AttendanceService,
	scheduleService *service.ScheduleService,
	deviceService *service.DeviceService,
	teacherService *service.TeacherService,
	scheduleRepo repository.ScheduleRepository,
	disciplineRepo repository.DisciplineRepository,
	userRepo repository.UserRepository,
	apRepo repository.AccessPointRepository,
	sessionRepo repository.SessionRepository,
	cfg *config.Config,
) *chi.Mux {
	r := chi.NewRouter()

	// CORS middleware
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"}, // адрес фронтенда
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-WiFi-AP-MAC"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // seconds
	}))

	// Глобальные middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middlewares.IPFilterMiddleware(cfg))
	r.Use(middlewares.APMiddleware) // добавляет MAC в контекст

	// Инициализация хендлеров
	authHandler := NewAuthHandler(authService)
	attendanceHandler := NewAttendanceHandler(attendanceService) // нужно будет реализовать
	scheduleHandler := NewScheduleHandler(scheduleService)       // нужно будет реализовать
	deviceHandler := NewDeviceHandler(deviceService)             // нужно будет реализовать
	teacherHandler := NewTeacherHandler(teacherService)
	adminHandler := NewAdminHandler(scheduleRepo, disciplineRepo, userRepo)
	accessPointHandler := NewAccessPointHandler(apRepo)

	// Публичные маршруты
	r.Post("/api/auth/login", authHandler.Login)

	// Защищённые маршруты
	r.Group(func(r chi.Router) {
		r.Use(middlewares.AuthMiddleware(cfg, sessionRepo))
		r.Post("/api/auth/logout", authHandler.Logout)
		r.Get("/api/auth/me", authHandler.GetMe)

		// Студенческие
		r.Post("/api/attendance/mark", attendanceHandler.Mark)
		r.Get("/api/attendance/history", attendanceHandler.History)
		r.Get("/api/schedule/current", scheduleHandler.Current)
		r.Get("/api/schedule/date", scheduleHandler.ByDate)

		// Устройства
		r.Get("/api/devices", deviceHandler.List)
		r.Post("/api/devices/confirm/{id}", deviceHandler.Confirm)

		// Преподавательские
		r.Get("/api/teacher/groups", teacherHandler.GetGroups)
		r.Get("/api/groups/{id}/students", teacherHandler.GetGroupStudents)
		r.Get("/api/groups/{id}/schedules", teacherHandler.GetGroupSchedules)
		r.Get("/api/attendance/schedule/{scheduleId}", teacherHandler.GetAttendanceBySchedule)
		r.Put("/api/attendance/{id}/status", teacherHandler.UpdateAttendanceStatus)

		// Административные
		r.Post("/api/schedule/import", scheduleHandler.ImportICS)

		// Точки доступа (только админ)
		r.Route("/api/access-points", func(r chi.Router) {
			r.Use(middlewares.AdminOnlyMiddleware)
			r.Get("/", accessPointHandler.List)
			r.Post("/", accessPointHandler.Create)
			r.Put("/{id}", accessPointHandler.Update)
			r.Delete("/{id}", accessPointHandler.Delete)
		})

		// Дополнительные админские маршруты
		r.Route("/api/admin", func(r chi.Router) {
			r.Use(middlewares.AdminOnlyMiddleware)
			r.Get("/schedules", adminHandler.ListSchedules)
			r.Post("/schedules", adminHandler.CreateSchedule)
			r.Put("/schedules/{id}", adminHandler.UpdateSchedule)
			r.Delete("/schedules/{id}", adminHandler.DeleteSchedule)
			r.Post("/import-users", adminHandler.ImportUsersCSV)
			r.Get("/devices", deviceHandler.ListAllDevices)
			r.Delete("/devices/{id}", deviceHandler.DeleteDevice)
		})
	})

	return r
}
