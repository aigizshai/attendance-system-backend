package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"

	"attendance-system-backend/internal/config"
	"attendance-system-backend/internal/repository/postgres"
	"attendance-system-backend/internal/service"
	"attendance-system-backend/internal/transport/rest"
)

func runMigrations(dbURL string) error {
	m, err := migrate.New("file://internal/migrations", dbURL)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	log.Println("Migrations applied successfully")
	return nil
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Миграции
	if err := runMigrations(cfg.DBURL); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// Подключение к БД
	pool, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}
	defer pool.Close()

	// Репозитории
	userRepo := postgres.NewUserRepo(pool)
	deviceRepo := postgres.NewDeviceRepo(pool)
	loginRepo := postgres.NewLoginHistoryRepo(pool)
	sessionRepo := postgres.NewSessionRepo(pool)
	scheduleRepo := postgres.NewScheduleRepo(pool)
	attendanceRepo := postgres.NewAttendanceRepo(pool)
	apRepo := postgres.NewAccessPointRepo(pool)
	importRepo := postgres.NewImportRepo(pool)
	disciplineRepo := postgres.NewDisciplineRepo(pool) // <-- создаём

	// Сервисы
	authService := service.NewAuthService(userRepo, deviceRepo, loginRepo, sessionRepo, cfg)
	attendanceService := service.NewAttendanceService(attendanceRepo, scheduleRepo, apRepo)
	scheduleService := service.NewScheduleService(scheduleRepo, importRepo, userRepo)
	deviceService := service.NewDeviceService(deviceRepo)
	teacherService := service.NewTeacherService(scheduleRepo, userRepo, attendanceRepo)

	// Роутер (accessPointHandler создаётся внутри router)
	router := rest.NewRouter(
		authService,
		attendanceService,
		scheduleService,
		deviceService,
		teacherService,
		scheduleRepo,
		disciplineRepo, // <-- передаём
		userRepo,
		apRepo,
		sessionRepo,
		cfg,
	)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
	log.Println("Server exited")
}
