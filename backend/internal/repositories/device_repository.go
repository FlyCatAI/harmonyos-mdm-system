package repositories

import (
	"context"
	"database/sql"
	"errors"
	"harmonyos-mdm/internal/models"
	"time"
)

type DeviceRepository interface {
	Create(ctx context.Context, device *models.Device) error
	GetByID(ctx context.Context, id string) (*models.Device, error)
	GetByDeviceSN(ctx context.Context, deviceSN string) (*models.Device, error)
	Update(ctx context.Context, device *models.Device) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, offset, limit int) ([]*models.Device, error)
	GetByGroupID(ctx context.Context, groupID string) ([]*models.Device, error)
	UpdateStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error
}

type deviceRepository struct {
	db *sql.DB
}

func NewDeviceRepository(db *sql.DB) DeviceRepository {
	return &deviceRepository{db: db}
}

func (r *deviceRepository) Create(ctx context.Context, device *models.Device) error {
	query := `
		INSERT INTO devices (device_sn, device_model, os_version, manufacturer, imei, mac_address, status, group_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRowContext(ctx, query,
		device.DeviceSN,
		device.DeviceModel,
		device.OSVersion,
		device.Manufacturer,
		device.IMEI,
		device.MacAddress,
		device.Status,
		device.GroupID,
	).Scan(&device.ID, &device.CreatedAt, &device.UpdatedAt)
}

func scanDevice(rows interface{ Scan(...any) error }, d *models.Device) error {
	return rows.Scan(
		&d.ID,
		&d.DeviceSN,
		&d.DeviceModel,
		&d.OSVersion,
		&d.Manufacturer,
		&d.IMEI,
		&d.MacAddress,
		&d.Status,
		&d.GroupID,
		&d.LastSeenAt,
		&d.CreatedAt,
		&d.UpdatedAt,
	)
}

func (r *deviceRepository) GetByID(ctx context.Context, id string) (*models.Device, error) {
	device := &models.Device{}
	query := `
		SELECT id, device_sn, device_model, os_version, manufacturer, imei, mac_address,
			   status, group_id, last_seen_at, created_at, updated_at
		FROM devices
		WHERE id = $1
	`
	err := scanDevice(r.db.QueryRowContext(ctx, query, id), device)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	return device, nil
}

func (r *deviceRepository) GetByDeviceSN(ctx context.Context, deviceSN string) (*models.Device, error) {
	device := &models.Device{}
	query := `
		SELECT id, device_sn, device_model, os_version, manufacturer, imei, mac_address,
			   status, group_id, last_seen_at, created_at, updated_at
		FROM devices
		WHERE device_sn = $1
	`
	err := scanDevice(r.db.QueryRowContext(ctx, query, deviceSN), device)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	return device, nil
}

func (r *deviceRepository) Update(ctx context.Context, device *models.Device) error {
	query := `
		UPDATE devices
		SET device_model = $1, os_version = $2, manufacturer = $3, imei = $4,
			mac_address = $5, status = $6, group_id = $7, updated_at = $8
		WHERE id = $9
	`
	result, err := r.db.ExecContext(ctx, query,
		device.DeviceModel,
		device.OSVersion,
		device.Manufacturer,
		device.IMEI,
		device.MacAddress,
		device.Status,
		device.GroupID,
		time.Now(),
		device.ID,
	)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrDeviceNotFound
	}
	return nil
}

func (r *deviceRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM devices WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrDeviceNotFound
	}
	return nil
}

func (r *deviceRepository) List(ctx context.Context, offset, limit int) ([]*models.Device, error) {
	query := `
		SELECT id, device_sn, device_model, os_version, manufacturer, imei, mac_address,
			   status, group_id, last_seen_at, created_at, updated_at
		FROM devices
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []*models.Device
	for rows.Next() {
		device := &models.Device{}
		if err := scanDevice(rows, device); err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return devices, nil
}

func (r *deviceRepository) GetByGroupID(ctx context.Context, groupID string) ([]*models.Device, error) {
	query := `
		SELECT id, device_sn, device_model, os_version, manufacturer, imei, mac_address,
			   status, group_id, last_seen_at, created_at, updated_at
		FROM devices
		WHERE group_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []*models.Device
	for rows.Next() {
		device := &models.Device{}
		if err := scanDevice(rows, device); err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return devices, nil
}

func (r *deviceRepository) UpdateStatus(ctx context.Context, deviceID string, status models.DeviceStatus) error {
	query := `
		UPDATE devices
		SET status = $1, last_seen_at = $2, updated_at = $3
		WHERE id = $4
	`
	result, err := r.db.ExecContext(ctx, query, status, time.Now(), time.Now(), deviceID)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrDeviceNotFound
	}
	return nil
}
