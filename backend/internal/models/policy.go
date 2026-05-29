package models

import (
	"encoding/json"
	"time"
)

type PolicyType string

const (
	PolicyTypeWifi     PolicyType = "wifi"
	PolicyTypeVPN      PolicyType = "vpn"
	PolicyTypeSecurity PolicyType = "security"
	PolicyTypeSystem   PolicyType = "system"
)

type Policy struct {
	ID          string          `json:"id" db:"id"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	Type        PolicyType      `json:"type" db:"type"`
	Config      json.RawMessage `json:"config" db:"config"`
	IsActive    bool            `json:"is_active" db:"is_active"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

type DevicePolicy struct {
	ID        string     `json:"id" db:"id"`
	DeviceID  string     `json:"device_id" db:"device_id"`
	PolicyID  string     `json:"policy_id" db:"policy_id"`
	Status    string     `json:"status" db:"status"`
	AppliedAt *time.Time `json:"applied_at" db:"applied_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}
