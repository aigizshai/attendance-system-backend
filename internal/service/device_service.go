package service

import (
	"attendance-system-backend/internal/models"
	"attendance-system-backend/internal/repository"
	"context"
)

type DeviceService struct {
	deviceRepo repository.DeviceRepository
}

func NewDeviceService(deviceRepo repository.DeviceRepository) *DeviceService {
	return &DeviceService{deviceRepo: deviceRepo}
}

func (s *DeviceService) ListUserDevices(ctx context.Context, userID int) ([]models.Device, error) {
	return s.deviceRepo.ListByUser(ctx, userID)
}

func (s *DeviceService) ConfirmDevice(ctx context.Context, deviceID int) error {
	return s.deviceRepo.UpdateConfirmed(ctx, deviceID, true)
}
