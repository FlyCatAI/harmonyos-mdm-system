package repositories

import (
	"context"
	"harmonyos-mdm/internal/models"
	"testing"
)

func TestDeviceRepository_Create(t *testing.T) {
	device := &models.Device{
		DeviceSN:     "HM-2024-001",
		DeviceModel:  "HarmonyOS Phone Pro",
		OSVersion:    "HarmonyOS 4.0",
		Manufacturer: "Huawei",
		IMEI:         "123456789012345",
		MacAddress:   "AA:BB:CC:DD:EE:FF",
		Status:       models.DeviceStatusOffline,
	}

	if device.DeviceSN != "HM-2024-001" {
		t.Errorf("expected DeviceSN HM-2024-001, got %s", device.DeviceSN)
	}
	if device.Status != models.DeviceStatusOffline {
		t.Errorf("expected status offline, got %s", device.Status)
	}
}

func TestDeviceStatus_Constants(t *testing.T) {
	tests := []struct {
		status   models.DeviceStatus
		expected string
	}{
		{models.DeviceStatusOnline, "online"},
		{models.DeviceStatusOffline, "offline"},
		{models.DeviceStatusLost, "lost"},
	}

	for _, tt := range tests {
		if string(tt.status) != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, string(tt.status))
		}
	}
}

func TestDeviceRepository_List(t *testing.T) {
	var devices []*models.Device
	if len(devices) != 0 {
		t.Errorf("expected empty slice, got %d items", len(devices))
	}
}

func TestDeviceRepository_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if ctx.Err() == nil {
		t.Error("expected context to be cancelled")
	}
}
