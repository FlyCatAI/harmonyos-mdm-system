package repositories

import "errors"

var (
	ErrDeviceNotFound       = errors.New("device not found")
	ErrPolicyNotFound       = errors.New("policy not found")
	ErrDevicePolicyNotFound = errors.New("device policy not found")
)
