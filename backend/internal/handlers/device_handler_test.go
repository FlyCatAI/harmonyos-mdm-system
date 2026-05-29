package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"harmonyos-mdm/internal/models"
	"harmonyos-mdm/internal/repositories"
	"harmonyos-mdm/internal/services"

	"github.com/gin-gonic/gin"
)

type mockDeviceService struct {
	devices map[string]*models.Device
}

func newMockDeviceService() *mockDeviceService {
	return &mockDeviceService{
		devices: make(map[string]*models.Device),
	}
}

func (m *mockDeviceService) RegisterDevice(ctx context.Context, device *models.Device) error {
	if device.ID == "" {
		device.ID = "test-id-1"
	}
	device.Status = models.DeviceStatusOnline
	m.devices[device.ID] = device
	return nil
}

func (m *mockDeviceService) GetDevice(ctx context.Context, id string) (*models.Device, error) {
	if device, ok := m.devices[id]; ok {
		return device, nil
	}
	return nil, repositories.ErrDeviceNotFound
}

func (m *mockDeviceService) GetDeviceBySN(ctx context.Context, deviceSN string) (*models.Device, error) {
	for _, device := range m.devices {
		if device.DeviceSN == deviceSN {
			return device, nil
		}
	}
	return nil, repositories.ErrDeviceNotFound
}

func (m *mockDeviceService) UpdateDevice(ctx context.Context, device *models.Device) error {
	if _, ok := m.devices[device.ID]; !ok {
		return repositories.ErrDeviceNotFound
	}
	m.devices[device.ID] = device
	return nil
}

func (m *mockDeviceService) DeleteDevice(ctx context.Context, id string) error {
	if _, ok := m.devices[id]; !ok {
		return repositories.ErrDeviceNotFound
	}
	delete(m.devices, id)
	return nil
}

func (m *mockDeviceService) ListDevices(ctx context.Context, offset, limit int) ([]*models.Device, error) {
	var devices []*models.Device
	i := 0
	for _, device := range m.devices {
		if i >= offset && i < offset+limit {
			devices = append(devices, device)
		}
		i++
	}
	return devices, nil
}

func (m *mockDeviceService) GetDevicesByGroup(ctx context.Context, groupID string) ([]*models.Device, error) {
	var devices []*models.Device
	for _, device := range m.devices {
		if device.GroupID != nil && *device.GroupID == groupID {
			devices = append(devices, device)
		}
	}
	return devices, nil
}

func (m *mockDeviceService) UpdateDeviceStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error {
	if device, ok := m.devices[deviceID]; ok {
		device.Status = status
		return nil
	}
	return repositories.ErrDeviceNotFound
}

func (m *mockDeviceService) Heartbeat(ctx context.Context, deviceSN string) error {
	for _, device := range m.devices {
		if device.DeviceSN == deviceSN {
			device.Status = models.DeviceStatusOnline
			return nil
		}
	}
	return repositories.ErrDeviceNotFound
}

func setupTestRouter(deviceService services.DeviceService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	handler := NewDeviceHandler(deviceService)
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	return router
}

func TestDeviceHandler_RegisterDevice(t *testing.T) {
	mockService := newMockDeviceService()
	router := setupTestRouter(mockService)

	device := models.Device{
		DeviceSN:     "TEST-001",
		DeviceModel:  "Test Model",
		OSVersion:    "HarmonyOS 4.0",
		Manufacturer: "Test Manufacturer",
	}

	jsonDevice, _ := json.Marshal(device)

	req, _ := http.NewRequest("POST", "/api/v1/devices/", bytes.NewBuffer(jsonDevice))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("期望状态码 %d, 得到 %d", http.StatusCreated, w.Code)
	}

	var response models.Device
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.DeviceSN != device.DeviceSN {
		t.Errorf("期望设备序列号 %s, 得到 %s", device.DeviceSN, response.DeviceSN)
	}
}

func TestDeviceHandler_GetDevice(t *testing.T) {
	mockService := newMockDeviceService()
	router := setupTestRouter(mockService)

	testDevice := &models.Device{
		ID:           "test-id-1",
		DeviceSN:     "TEST-001",
		DeviceModel:  "Test Model",
		OSVersion:    "HarmonyOS 4.0",
		Manufacturer: "Test Manufacturer",
		Status:       models.DeviceStatusOnline,
	}
	mockService.devices[testDevice.ID] = testDevice

	req, _ := http.NewRequest("GET", "/api/v1/devices/test-id-1", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 %d, 得到 %d", http.StatusOK, w.Code)
	}

	var response models.Device
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.DeviceSN != testDevice.DeviceSN {
		t.Errorf("期望设备序列号 %s, 得到 %s", testDevice.DeviceSN, response.DeviceSN)
	}
}

func TestDeviceHandler_GetDeviceNotFound(t *testing.T) {
	mockService := newMockDeviceService()
	router := setupTestRouter(mockService)

	req, _ := http.NewRequest("GET", "/api/v1/devices/non-existent", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("期望状态码 %d, 得到 %d", http.StatusNotFound, w.Code)
	}
}

func TestDeviceHandler_DeleteDevice(t *testing.T) {
	mockService := newMockDeviceService()
	router := setupTestRouter(mockService)

	testDevice := &models.Device{
		ID:          "test-id-1",
		DeviceSN:    "TEST-001",
		DeviceModel: "Test Model",
		Status:      models.DeviceStatusOnline,
	}
	mockService.devices[testDevice.ID] = testDevice

	req, _ := http.NewRequest("DELETE", "/api/v1/devices/test-id-1", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 %d, 得到 %d", http.StatusOK, w.Code)
	}
}

func TestDeviceHandler_Heartbeat(t *testing.T) {
	mockService := newMockDeviceService()
	router := setupTestRouter(mockService)

	testDevice := &models.Device{
		ID:       "test-id-1",
		DeviceSN: "TEST-001",
		Status:   models.DeviceStatusOffline,
	}
	mockService.devices[testDevice.ID] = testDevice

	requestBody := map[string]string{"device_sn": "TEST-001"}
	jsonBody, _ := json.Marshal(requestBody)

	req, _ := http.NewRequest("POST", "/api/v1/devices/heartbeat", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 %d, 得到 %d", http.StatusOK, w.Code)
	}
}
