package domain

import (
	"context"

	"github.com/google/uuid"
)

type CategoryRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*Category, error)
	FindAll(ctx context.Context) ([]*Category, error)
	FindByModule(ctx context.Context, module Module) ([]*Category, error)
	Save(ctx context.Context, c *Category) (*Category, error)
	Update(ctx context.Context, c *Category) (*Category, error)
}
