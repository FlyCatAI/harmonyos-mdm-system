package services

import (
	"context"
	"encoding/json"
	"testing"

	"harmonyos-mdm/internal/models"
	"harmonyos-mdm/internal/repositories"
)

type mockPolicyRepository struct {
	policies map[string]*models.Policy
}

func newMockPolicyRepository() *mockPolicyRepository {
	return &mockPolicyRepository{
		policies: make(map[string]*models.Policy),
	}
}

func (m *mockPolicyRepository) Create(ctx context.Context, policy *models.Policy) error {
	policy.ID = "test-policy-id"
	m.policies[policy.ID] = policy
	return nil
}

func (m *mockPolicyRepository) GetByID(ctx context.Context, id string) (*models.Policy, error) {
	policy, ok := m.policies[id]
	if !ok {
		return nil, repositories.ErrPolicyNotFound
	}
	return policy, nil
}

func (m *mockPolicyRepository) Update(ctx context.Context, policy *models.Policy) error {
	if _, ok := m.policies[policy.ID]; !ok {
		return repositories.ErrPolicyNotFound
	}
	m.policies[policy.ID] = policy
	return nil
}

func (m *mockPolicyRepository) Delete(ctx context.Context, id string) error {
	if _, ok := m.policies[id]; !ok {
		return repositories.ErrPolicyNotFound
	}
	delete(m.policies, id)
	return nil
}

func (m *mockPolicyRepository) List(ctx context.Context) ([]*models.Policy, error) {
	policies := make([]*models.Policy, 0, len(m.policies))
	for _, policy := range m.policies {
		policies = append(policies, policy)
	}
	return policies, nil
}

type mockDevicePolicyRepository struct {
	devicePolicies map[string]*models.DevicePolicy
}

func newMockDevicePolicyRepository() *mockDevicePolicyRepository {
	return &mockDevicePolicyRepository{
		devicePolicies: make(map[string]*models.DevicePolicy),
	}
}

func (m *mockDevicePolicyRepository) Create(ctx context.Context, devicePolicy *models.DevicePolicy) error {
	key := devicePolicy.DeviceID + ":" + devicePolicy.PolicyID
	devicePolicy.ID = "test-device-policy-id"
	m.devicePolicies[key] = devicePolicy
	return nil
}

func (m *mockDevicePolicyRepository) Delete(ctx context.Context, deviceID, policyID string) error {
	key := deviceID + ":" + policyID
	if _, ok := m.devicePolicies[key]; !ok {
		return repositories.ErrDevicePolicyNotFound
	}
	delete(m.devicePolicies, key)
	return nil
}

func (m *mockDevicePolicyRepository) GetByDeviceID(ctx context.Context, deviceID string) ([]*models.DevicePolicy, error) {
	var devicePolicies []*models.DevicePolicy
	for _, dp := range m.devicePolicies {
		if dp.DeviceID == deviceID {
			devicePolicies = append(devicePolicies, dp)
		}
	}
	return devicePolicies, nil
}

func TestCreatePolicy(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policy := &models.Policy{
		Name:        "Test WiFi Policy",
		Description: "Test policy for WiFi",
		Type:        models.PolicyTypeWifi,
		Config:      json.RawMessage(`{"ssid":"TestSSID"}`),
		IsActive:    true,
	}

	err := service.CreatePolicy(context.Background(), policy)
	if err != nil {
		t.Errorf("CreatePolicy failed: %v", err)
	}

	if policy.ID == "" {
		t.Error("Policy ID should be set after creation")
	}
}

func TestCreatePolicyWithInvalidConfig(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policy := &models.Policy{
		Name:        "Test WiFi Policy",
		Description: "Test policy for WiFi",
		Type:        models.PolicyTypeWifi,
		Config:      json.RawMessage(`{"invalid":"config"}`),
		IsActive:    true,
	}

	err := service.CreatePolicy(context.Background(), policy)
	if err == nil {
		t.Error("CreatePolicy should fail with invalid WiFi config")
	}
}

func TestGetPolicy(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policy := &models.Policy{
		Name:        "Test WiFi Policy",
		Description: "Test policy for WiFi",
		Type:        models.PolicyTypeWifi,
		Config:      json.RawMessage(`{"ssid":"TestSSID"}`),
		IsActive:    true,
	}

	err := service.CreatePolicy(context.Background(), policy)
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	retrievedPolicy, err := service.GetPolicy(context.Background(), policy.ID)
	if err != nil {
		t.Errorf("GetPolicy failed: %v", err)
	}

	if retrievedPolicy.Name != policy.Name {
		t.Errorf("Expected policy name %s, got %s", policy.Name, retrievedPolicy.Name)
	}
}

func TestUpdatePolicy(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policy := &models.Policy{
		Name:        "Test WiFi Policy",
		Description: "Test policy for WiFi",
		Type:        models.PolicyTypeWifi,
		Config:      json.RawMessage(`{"ssid":"TestSSID"}`),
		IsActive:    true,
	}

	err := service.CreatePolicy(context.Background(), policy)
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	policy.Name = "Updated WiFi Policy"
	err = service.UpdatePolicy(context.Background(), policy)
	if err != nil {
		t.Errorf("UpdatePolicy failed: %v", err)
	}

	retrievedPolicy, err := service.GetPolicy(context.Background(), policy.ID)
	if err != nil {
		t.Errorf("GetPolicy failed: %v", err)
	}

	if retrievedPolicy.Name != "Updated WiFi Policy" {
		t.Errorf("Expected policy name 'Updated WiFi Policy', got %s", retrievedPolicy.Name)
	}
}

func TestDeletePolicy(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policy := &models.Policy{
		Name:        "Test WiFi Policy",
		Description: "Test policy for WiFi",
		Type:        models.PolicyTypeWifi,
		Config:      json.RawMessage(`{"ssid":"TestSSID"}`),
		IsActive:    true,
	}

	err := service.CreatePolicy(context.Background(), policy)
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	err = service.DeletePolicy(context.Background(), policy.ID)
	if err != nil {
		t.Errorf("DeletePolicy failed: %v", err)
	}

	_, err = service.GetPolicy(context.Background(), policy.ID)
	if err != repositories.ErrPolicyNotFound {
		t.Error("Expected policy not found error after deletion")
	}
}

func TestListPolicies(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policies := []*models.Policy{
		{
			Name:   "WiFi Policy 1",
			Type:   models.PolicyTypeWifi,
			Config: json.RawMessage(`{"ssid":"SSID1"}`),
		},
		{
			Name:   "VPN Policy 1",
			Type:   models.PolicyTypeVPN,
			Config: json.RawMessage(`{"server":"vpn.example.com"}`),
		},
	}

	for _, policy := range policies {
		err := service.CreatePolicy(context.Background(), policy)
		if err != nil {
			t.Fatalf("CreatePolicy failed: %v", err)
		}
	}

	allPolicies, err := service.ListPolicies(context.Background())
	if err != nil {
		t.Errorf("ListPolicies failed: %v", err)
	}

	if len(allPolicies) != 2 {
		t.Errorf("Expected 2 policies, got %d", len(allPolicies))
	}
}

func TestApplyPolicyToDevice(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policy := &models.Policy{
		Name:   "Test WiFi Policy",
		Type:   models.PolicyTypeWifi,
		Config: json.RawMessage(`{"ssid":"TestSSID"}`),
	}

	err := service.CreatePolicy(context.Background(), policy)
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	err = service.ApplyPolicyToDevice(context.Background(), "device-123", policy.ID)
	if err != nil {
		t.Errorf("ApplyPolicyToDevice failed: %v", err)
	}
}

func TestRemovePolicyFromDevice(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policy := &models.Policy{
		Name:   "Test WiFi Policy",
		Type:   models.PolicyTypeWifi,
		Config: json.RawMessage(`{"ssid":"TestSSID"}`),
	}

	err := service.CreatePolicy(context.Background(), policy)
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	err = service.ApplyPolicyToDevice(context.Background(), "device-123", policy.ID)
	if err != nil {
		t.Fatalf("ApplyPolicyToDevice failed: %v", err)
	}

	err = service.RemovePolicyFromDevice(context.Background(), "device-123", policy.ID)
	if err != nil {
		t.Errorf("RemovePolicyFromDevice failed: %v", err)
	}
}

func TestGetDevicePolicies(t *testing.T) {
	policyRepo := newMockPolicyRepository()
	devicePolicyRepo := newMockDevicePolicyRepository()
	service := NewPolicyService(policyRepo, devicePolicyRepo)

	policy1 := &models.Policy{
		Name:   "WiFi Policy",
		Type:   models.PolicyTypeWifi,
		Config: json.RawMessage(`{"ssid":"SSID1"}`),
	}

	policy2 := &models.Policy{
		Name:   "VPN Policy",
		Type:   models.PolicyTypeVPN,
		Config: json.RawMessage(`{"server":"vpn.example.com"}`),
	}

	err := service.CreatePolicy(context.Background(), policy1)
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	err = service.CreatePolicy(context.Background(), policy2)
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	err = service.ApplyPolicyToDevice(context.Background(), "device-123", policy1.ID)
	if err != nil {
		t.Fatalf("ApplyPolicyToDevice failed: %v", err)
	}

	err = service.ApplyPolicyToDevice(context.Background(), "device-123", policy2.ID)
	if err != nil {
		t.Fatalf("ApplyPolicyToDevice failed: %v", err)
	}

	devicePolicies, err := service.GetDevicePolicies(context.Background(), "device-123")
	if err != nil {
		t.Errorf("GetDevicePolicies failed: %v", err)
	}

	if len(devicePolicies) != 2 {
		t.Errorf("Expected 2 device policies, got %d", len(devicePolicies))
	}
}
