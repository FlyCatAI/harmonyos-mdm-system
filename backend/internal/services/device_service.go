package services

import (
	"context"
	"fmt"
	"harmonyos-mdm/internal/models"
	"harmonyos-mdm/internal/repositories"
	"time"
)

type DeviceService interface {
	RegisterDevice(ctx context.Context, device *models.Device) error
	GetDevice(ctx context.Context, id string) (*models.Device, error)
	GetDeviceBySN(ctx context.Context, deviceSN string) (*models.Device, error)
	UpdateDevice(ctx context.Context, device *models.Device) error
	DeleteDevice(ctx context.Context, id string) error
	ListDevices(ctx context.Context, offset, limit int) ([]*models.Device, error)
	GetDevicesByGroup(ctx context.Context, groupID string) ([]*models.Device, error)
	UpdateDeviceStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error
	Heartbeat(ctx context.Context, deviceSN string) error
}

type deviceService struct {
	deviceRepo repositories.DeviceRepository
}

func NewDeviceService(deviceRepo repositories.DeviceRepository) DeviceService {
	return &deviceService{
		deviceRepo: deviceRepo,
	}
}

func (s *deviceService) RegisterDevice(ctx context.Context, device *models.Device) error {
	if device.DeviceSN == "" {
		return fmt.Errorf("设备序列号不能为空")
	}
	if device.DeviceModel == "" {
		return fmt.Errorf("设备型号不能为空")
	}
	if device.Manufacturer == "" {
		return fmt.Errorf("制造商不能为空")
	}

	existingDevice, err := s.deviceRepo.GetByDeviceSN(ctx, device.DeviceSN)
	if err != nil && err != repositories.ErrDeviceNotFound {
		return fmt.Errorf("检查设备序列号失败: %w", err)
	}

	if existingDevice != nil {
		device.ID = existingDevice.ID
		device.CreatedAt = existingDevice.CreatedAt
		return s.deviceRepo.Update(ctx, device)
	}

	device.Status = models.DeviceStatusOffline
	return s.deviceRepo.Create(ctx, device)
}

func (s *deviceService) GetDevice(ctx context.Context, id string) (*models.Device, error) {
	return s.deviceRepo.GetByID(ctx, id)
}

func (s *deviceService) GetDeviceBySN(ctx context.Context, deviceSN string) (*models.Device, error) {
	return s.deviceRepo.GetByDeviceSN(ctx, deviceSN)
}

func (s *deviceService) UpdateDevice(ctx context.Context, device *models.Device) error {
	return s.deviceRepo.Update(ctx, device)
}

func (s *deviceService) DeleteDevice(ctx context.Context, id string) error {
	return s.deviceRepo.Delete(ctx, id)
}

func (s *deviceService) ListDevices(ctx context.Context, offset, limit int) ([]*models.Device, error) {
	return s.deviceRepo.List(ctx, offset, limit)
}

func (s *deviceService) GetDevicesByGroup(ctx context.Context, groupID string) ([]*models.Device, error) {
	return s.deviceRepo.GetByGroupID(ctx, groupID)
}

func (s *deviceService) UpdateDeviceStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error {
	return s.deviceRepo.UpdateStatus(ctx, deviceID, status)
}

func (s *deviceService) Heartbeat(ctx context.Context, deviceSN string) error {
	device, err := s.deviceRepo.GetByDeviceSN(ctx, deviceSN)
	if err != nil {
		return fmt.Errorf("获取设备信息失败: %w", err)
	}

	now := time.Now()
	device.Status = models.DeviceStatusOnline
	device.LastSeenAt = &now

	return s.deviceRepo.Update(ctx, device)
}
