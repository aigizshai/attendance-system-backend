package service

import (
	"attendance-system-backend/internal/config"
	"attendance-system-backend/internal/models"
	"attendance-system-backend/internal/repository"
	"attendance-system-backend/internal/utils"
	"context"
	"errors"
	"time"
)

type AuthService struct {
	userRepo    repository.UserRepository
	deviceRepo  repository.DeviceRepository
	loginRepo   repository.LoginHistoryRepository
	sessionRepo repository.SessionRepository
	cfg         *config.Config
}

func NewAuthService(
	userRepo repository.UserRepository,
	deviceRepo repository.DeviceRepository,
	loginRepo repository.LoginHistoryRepository,
	sessionRepo repository.SessionRepository,
	cfg *config.Config,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		deviceRepo:  deviceRepo,
		loginRepo:   loginRepo,
		sessionRepo: sessionRepo,
		cfg:         cfg,
	}
}

func (s *AuthService) Login(ctx context.Context, email, password, fingerprint, ip string) (string, error) {
	// 1. Получить пользователя
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		s.logFailedLogin(ctx, 0, fingerprint, ip)
		return "", errors.New("invalid credentials")
	}

	// 2. Проверка пароля
	if !utils.CheckPasswordHash(password, user.PasswordHash) {
		s.logFailedLogin(ctx, user.ID, fingerprint, ip)
		return "", errors.New("invalid credentials")
	}

	// 3. Лимит входов за 24 часа
	count, err := s.loginRepo.CountSuccessLoginsLast24h(ctx, user.ID)
	if err != nil {
		return "", err
	}
	if count >= s.cfg.MaxLoginsPerDay {
		s.logFailedLogin(ctx, user.ID, fingerprint, ip)
		return "", errors.New("daily login limit exceeded")
	}

	// 4. Проверка устройства
	device, err := s.deviceRepo.GetByUserAndFingerprint(ctx, user.ID, fingerprint)
	if err != nil {
		// Новое устройство – проверить количество неподтверждённых
		activeCount, err := s.deviceRepo.CountUnconfirmedActive(ctx, user.ID, 7)
		if err != nil {
			return "", err
		}
		if activeCount >= s.cfg.MaxDevicesUnconfirmed {
			s.logFailedLogin(ctx, user.ID, fingerprint, ip)
			return "", errors.New("too many unconfirmed devices. contact administrator")
		}
		device = &models.Device{
			UserID:          user.ID,
			FingerprintHash: fingerprint,
			DeviceType:      nil, // можно заполнить позже из user-agent
			FirstSeen:       time.Now(),
			LastSeen:        time.Now(),
			Confirmed:       false,
		}
		if err := s.deviceRepo.Create(ctx, device); err != nil {
			return "", err
		}
	} else {
		// Обновить last_seen
		_ = s.deviceRepo.UpdateLastSeen(ctx, device.ID)
	}

	// 5. Генерация JWT
	token, err := utils.GenerateJWT(user.ID, string(user.Role), s.cfg.JWTSecret, s.cfg.JWTExpiry)
	if err != nil {
		return "", err
	}

	// 6. Сохранить сессию
	tokenHash := utils.HashToken(token)
	session := &models.Session{
		UserID:          user.ID,
		TokenHash:       tokenHash,
		FingerprintHash: fingerprint,
		ExpiresAt:       time.Now().Add(s.cfg.JWTExpiry),
		Active:          true,
	}
	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return "", err
	}

	// 7. Логировать успешный вход
	s.logSuccessLogin(ctx, user.ID, fingerprint, ip)

	return token, nil
}

func (s *AuthService) Logout(ctx context.Context, tokenString, fingerprint string) error {
	tokenHash := utils.HashToken(tokenString)
	session, err := s.sessionRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return errors.New("session not found")
	}
	// Дополнительная проверка: fingerprint должен совпадать с тем, что в сессии
	if session.FingerprintHash != fingerprint {
		return errors.New("fingerprint mismatch")
	}
	return s.sessionRepo.Invalidate(ctx, session.ID)
}

func (s *AuthService) GetUserByToken(ctx context.Context, tokenString string) (*models.User, error) {
	claims, err := utils.ParseJWT(tokenString, s.cfg.JWTSecret)
	if err != nil {
		return nil, err
	}
	// Проверим, что сессия активна
	tokenHash := utils.HashToken(tokenString)
	session, err := s.sessionRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil || !session.Active {
		return nil, errors.New("invalid or expired session")
	}
	return s.userRepo.GetByID(ctx, claims.UserID)
}

func (s *AuthService) logSuccessLogin(ctx context.Context, userID int, fingerprint, ip string) {
	entry := &models.LoginHistory{
		UserID:          userID,
		FingerprintHash: &fingerprint,
		IPAddress:       &ip,
		Success:         true,
	}
	_ = s.loginRepo.Create(ctx, entry)
}

func (s *AuthService) logFailedLogin(ctx context.Context, userID int, fingerprint, ip string) {
	entry := &models.LoginHistory{
		UserID:          userID,
		FingerprintHash: &fingerprint,
		IPAddress:       &ip,
		Success:         false,
	}
	_ = s.loginRepo.Create(ctx, entry)
}
