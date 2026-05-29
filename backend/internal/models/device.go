package models

import (
	"time"
)

type DeviceStatus string

const (
	DeviceStatusOnline  DeviceStatus = "online"
	DeviceStatusOffline DeviceStatus = "offline"
	DeviceStatusLost    DeviceStatus = "lost"
)

type Device struct {
	ID           string       `json:"id" db:"id"`
	DeviceSN     string       `json:"device_sn" db:"device_sn"`
	DeviceModel  string       `json:"device_model" db:"device_model"`
	OSVersion    string       `json:"os_version" db:"os_version"`
	Manufacturer string       `json:"manufacturer" db:"manufacturer"`
	IMEI         string       `json:"imei" db:"imei"`
	MacAddress   string       `json:"mac_address" db:"mac_address"`
	Status       DeviceStatus `json:"status" db:"status"`
	GroupID      *string      `json:"group_id" db:"group_id"`
	LastSeenAt   *time.Time   `json:"last_seen_at" db:"last_seen_at"`
	CreatedAt    time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at" db:"updated_at"`
}

type DeviceGroup struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	ParentID    *string   `json:"parent_id" db:"parent_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
