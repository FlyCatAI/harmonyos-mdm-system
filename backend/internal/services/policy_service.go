package services

import (
	"context"
	"encoding/json"
	"fmt"
	"harmonyos-mdm/internal/models"
	"harmonyos-mdm/internal/repositories"
	"time"
)

type PolicyService interface {
	CreatePolicy(ctx context.Context, policy *models.Policy) error
	GetPolicy(ctx context.Context, id string) (*models.Policy, error)
	UpdatePolicy(ctx context.Context, policy *models.Policy) error
	DeletePolicy(ctx context.Context, id string) error
	ListPolicies(ctx context.Context) ([]*models.Policy, error)
	ApplyPolicyToDevice(ctx context.Context, deviceID, policyID string) error
	RemovePolicyFromDevice(ctx context.Context, deviceID, policyID string) error
	GetDevicePolicies(ctx context.Context, deviceID string) ([]*models.Policy, error)
}

type policyService struct {
	policyRepo       repositories.PolicyRepository
	devicePolicyRepo repositories.DevicePolicyRepository
}

func NewPolicyService(policyRepo repositories.PolicyRepository, devicePolicyRepo repositories.DevicePolicyRepository) PolicyService {
	return &policyService{
		policyRepo:       policyRepo,
		devicePolicyRepo: devicePolicyRepo,
	}
}

func validatePolicyConfig(policyType models.PolicyType, config json.RawMessage) error {
	switch policyType {
	case models.PolicyTypeWifi:
		var wifiConfig map[string]interface{}
		if err := json.Unmarshal(config, &wifiConfig); err != nil {
			return err
		}
		if _, ok := wifiConfig["ssid"]; !ok {
			return fmt.Errorf("WiFi策略必须包含SSID")
		}

	case models.PolicyTypeVPN:
		var vpnConfig map[string]interface{}
		if err := json.Unmarshal(config, &vpnConfig); err != nil {
			return err
		}
		if _, ok := vpnConfig["server"]; !ok {
			return fmt.Errorf("VPN策略必须包含服务器地址")
		}

	case models.PolicyTypeSecurity:
		var securityConfig map[string]interface{}
		if err := json.Unmarshal(config, &securityConfig); err != nil {
			return err
		}
		// 验证安全策略配置

	case models.PolicyTypeSystem:
		var systemConfig map[string]interface{}
		if err := json.Unmarshal(config, &systemConfig); err != nil {
			return err
		}
		// 验证系统策略配置

	default:
		return fmt.Errorf("不支持的策略类型: %s", policyType)
	}

	return nil
}

func (s *policyService) CreatePolicy(ctx context.Context, policy *models.Policy) error {
	if policy.Name == "" {
		return fmt.Errorf("策略名称不能为空")
	}

	if err := validatePolicyConfig(policy.Type, policy.Config); err != nil {
		return fmt.Errorf("策略配置验证失败: %w", err)
	}

	now := time.Now()
	policy.CreatedAt = now
	policy.UpdatedAt = now

	return s.policyRepo.Create(ctx, policy)
}

func (s *policyService) GetPolicy(ctx context.Context, id string) (*models.Policy, error) {
	return s.policyRepo.GetByID(ctx, id)
}

func (s *policyService) UpdatePolicy(ctx context.Context, policy *models.Policy) error {
	if policy.Name == "" {
		return fmt.Errorf("策略名称不能为空")
	}

	if err := validatePolicyConfig(policy.Type, policy.Config); err != nil {
		return fmt.Errorf("策略配置验证失败: %w", err)
	}

	policy.UpdatedAt = time.Now()
	return s.policyRepo.Update(ctx, policy)
}

func (s *policyService) DeletePolicy(ctx context.Context, id string) error {
	return s.policyRepo.Delete(ctx, id)
}

func (s *policyService) ListPolicies(ctx context.Context) ([]*models.Policy, error) {
	return s.policyRepo.List(ctx)
}

func (s *policyService) ApplyPolicyToDevice(ctx context.Context, deviceID, policyID string) error {
	_, err := s.policyRepo.GetByID(ctx, policyID)
	if err != nil {
		return fmt.Errorf("获取策略失败: %w", err)
	}

	devicePolicy := &models.DevicePolicy{
		DeviceID: deviceID,
		PolicyID: policyID,
		Status:   "applied",
	}

	now := time.Now()
	devicePolicy.AppliedAt = &now
	devicePolicy.CreatedAt = now

	return s.devicePolicyRepo.Create(ctx, devicePolicy)
}

func (s *policyService) RemovePolicyFromDevice(ctx context.Context, deviceID, policyID string) error {
	return s.devicePolicyRepo.Delete(ctx, deviceID, policyID)
}

func (s *policyService) GetDevicePolicies(ctx context.Context, deviceID string) ([]*models.Policy, error) {
	devicePolicies, err := s.devicePolicyRepo.GetByDeviceID(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	var policies []*models.Policy
	for _, dp := range devicePolicies {
		policy, err := s.policyRepo.GetByID(ctx, dp.PolicyID)
		if err != nil {
			return nil, err
		}
		policies = append(policies, policy)
	}

	return policies, nil
}
