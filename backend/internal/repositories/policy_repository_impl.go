package repositories

import (
	"context"
	"database/sql"
	"errors"
	"harmonyos-mdm/internal/models"
	"time"
)

type policyRepository struct {
	db *sql.DB
}

func NewPolicyRepository(db *sql.DB) PolicyRepository {
	return &policyRepository{db: db}
}

func (r *policyRepository) Create(ctx context.Context, policy *models.Policy) error {
	query := `
		INSERT INTO policies (name, description, type, config, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	return r.db.QueryRowContext(ctx, query,
		policy.Name,
		policy.Description,
		policy.Type,
		policy.Config,
		policy.IsActive,
		policy.CreatedAt,
		policy.UpdatedAt,
	).Scan(&policy.ID)
}

func (r *policyRepository) GetByID(ctx context.Context, id string) (*models.Policy, error) {
	policy := &models.Policy{}
	query := `
		SELECT id, name, description, type, config, is_active, created_at, updated_at
		FROM policies
		WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&policy.ID,
		&policy.Name,
		&policy.Description,
		&policy.Type,
		&policy.Config,
		&policy.IsActive,
		&policy.CreatedAt,
		&policy.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPolicyNotFound
		}
		return nil, err
	}
	return policy, nil
}

func (r *policyRepository) Update(ctx context.Context, policy *models.Policy) error {
	query := `
		UPDATE policies
		SET name = $1, description = $2, type = $3, config = $4, is_active = $5, updated_at = $6
		WHERE id = $7
	`
	result, err := r.db.ExecContext(ctx, query,
		policy.Name,
		policy.Description,
		policy.Type,
		policy.Config,
		policy.IsActive,
		time.Now(),
		policy.ID,
	)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrPolicyNotFound
	}
	return nil
}

func (r *policyRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM policies WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrPolicyNotFound
	}
	return nil
}

func (r *policyRepository) List(ctx context.Context) ([]*models.Policy, error) {
	query := `
		SELECT id, name, description, type, config, is_active, created_at, updated_at
		FROM policies
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []*models.Policy
	for rows.Next() {
		policy := &models.Policy{}
		err := rows.Scan(
			&policy.ID,
			&policy.Name,
			&policy.Description,
			&policy.Type,
			&policy.Config,
			&policy.IsActive,
			&policy.CreatedAt,
			&policy.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		policies = append(policies, policy)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return policies, nil
}
