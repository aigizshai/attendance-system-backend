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
func (s *DeviceService) ListAllDevices(ctx context.Context) ([]models.Device, error) {
	return s.deviceRepo.ListAll(ctx)
}

func (s *DeviceService) DeleteDevice(ctx context.Context, deviceID int) error {
	return s.deviceRepo.DeleteByID(ctx, deviceID)
}
