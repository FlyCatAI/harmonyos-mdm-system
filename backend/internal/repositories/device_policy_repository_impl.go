package repositories

import (
	"context"
	"database/sql"
	"errors"
	"harmonyos-mdm/internal/models"
	"time"
)

type devicePolicyRepository struct {
	db *sql.DB
}

func NewDevicePolicyRepository(db *sql.DB) DevicePolicyRepository {
	return &devicePolicyRepository{db: db}
}

func (r *devicePolicyRepository) Create(ctx context.Context, devicePolicy *models.DevicePolicy) error {
	query := `
		INSERT INTO device_policies (device_id, policy_id, status, applied_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	return r.db.QueryRowContext(ctx, query,
		devicePolicy.DeviceID,
		devicePolicy.PolicyID,
		devicePolicy.Status,
		devicePolicy.AppliedAt,
		devicePolicy.CreatedAt,
	).Scan(&devicePolicy.ID)
}

func (r *devicePolicyRepository) Delete(ctx context.Context, deviceID, policyID string) error {
	query := `DELETE FROM device_policies WHERE device_id = $1 AND policy_id = $2`
	result, err := r.db.ExecContext(ctx, query, deviceID, policyID)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrDevicePolicyNotFound
	}
	return nil
}

func (r *devicePolicyRepository) GetByDeviceID(ctx context.Context, deviceID string) ([]*models.DevicePolicy, error) {
	query := `
		SELECT id, device_id, policy_id, status, applied_at, created_at
		FROM device_policies
		WHERE device_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, deviceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devicePolicies []*models.DevicePolicy
	for rows.Next() {
		dp := &models.DevicePolicy{}
		var appliedAt sql.NullTime
		err := rows.Scan(
			&dp.ID,
			&dp.DeviceID,
			&dp.PolicyID,
			&dp.Status,
			&appliedAt,
			&dp.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if appliedAt.Valid {
			dp.AppliedAt = &appliedAt.Time
		}
		devicePolicies = append(devicePolicies, dp)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return devicePolicies, nil
}
