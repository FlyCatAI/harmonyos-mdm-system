package repositories

import (
	"context"
	"harmonyos-mdm/internal/models"
)

type PolicyRepository interface {
	Create(ctx context.Context, policy *models.Policy) error
	GetByID(ctx context.Context, id string) (*models.Policy, error)
	Update(ctx context.Context, policy *models.Policy) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*models.Policy, error)
}