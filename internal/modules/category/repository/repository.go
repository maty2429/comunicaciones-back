package repository

import (
	"context"
	"errors"
	"time"

	"comunicaciones/internal/modules/category/domain"
	"comunicaciones/internal/shared/apperror"
	"comunicaciones/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type categoryPostgresRepo struct {
	q *store.Queries
}

func New(q *store.Queries) domain.CategoryRepository {
	return &categoryPostgresRepo{q: q}
}

func (r *categoryPostgresRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Category, error) {
	row, err := r.q.GetCategory(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return toCategory(row), nil
}

func (r *categoryPostgresRepo) FindAll(ctx context.Context) ([]*domain.Category, error) {
	rows, err := r.q.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	return toCategories(rows), nil
}

func (r *categoryPostgresRepo) FindByModule(ctx context.Context, module domain.Module) ([]*domain.Category, error) {
	rows, err := r.q.ListCategoriesByModule(ctx, string(module))
	if err != nil {
		return nil, err
	}
	return toCategories(rows), nil
}

func (r *categoryPostgresRepo) Save(ctx context.Context, c *domain.Category) (*domain.Category, error) {
	row, err := r.q.CreateCategory(ctx, store.CreateCategoryParams{
		Name:   c.Name,
		Color:  c.Color,
		Module: string(c.Module),
	})
	if err != nil {
		return nil, err
	}
	return toCategory(row), nil
}

func (r *categoryPostgresRepo) Update(ctx context.Context, c *domain.Category) (*domain.Category, error) {
	row, err := r.q.UpdateCategory(ctx, store.UpdateCategoryParams{
		ID:     c.ID,
		Name:   c.Name,
		Color:  c.Color,
		Module: string(c.Module),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return toCategory(row), nil
}

// ── helpers ───────────────────────────────────────────────

func toCategory(s store.Category) *domain.Category {
	return &domain.Category{
		ID:        s.ID,
		Name:      s.Name,
		Color:     s.Color,
		Module:    domain.Module(s.Module),
		DeletedAt: pgtimePtrOf(s.DeletedAt),
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func toCategories(rows []store.Category) []*domain.Category {
	out := make([]*domain.Category, len(rows))
	for i, r := range rows {
		out[i] = toCategory(r)
	}
	return out
}

func pgtimePtrOf(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}
