package repositories

import (
	"context"
	"harmonyos-mdm/internal/models"
)

type DevicePolicyRepository interface {
	Create(ctx context.Context, devicePolicy *models.DevicePolicy) error
	Delete(ctx context.Context, deviceID, policyID string) error
	GetByDeviceID(ctx context.Context, deviceID string) ([]*models.DevicePolicy, error)
}
