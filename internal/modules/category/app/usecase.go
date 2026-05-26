package app

import (
	"context"

	"comunicaciones/internal/modules/category/domain"
	"comunicaciones/internal/shared/apperror"
	"github.com/google/uuid"
)

type CategoryUseCase struct {
	repo domain.CategoryRepository
}

func New(repo domain.CategoryRepository) *CategoryUseCase {
	return &CategoryUseCase{repo: repo}
}

// ── Commands ──────────────────────────────────────────────

func (uc *CategoryUseCase) Create(ctx context.Context, cmd CreateCategoryCmd) (*domain.Category, error) {
	if cmd.Name == "" {
		return nil, apperror.ErrInvalidInput
	}
	mod := domain.Module(cmd.Module)
	if !mod.IsValid() {
		return nil, apperror.ErrInvalidInput
	}

	return uc.repo.Save(ctx, &domain.Category{
		Name:   cmd.Name,
		Color:  cmd.Color,
		Module: mod,
	})
}

func (uc *CategoryUseCase) Update(ctx context.Context, cmd UpdateCategoryCmd) (*domain.Category, error) {
	if cmd.Name == nil && !cmd.Color.Set && cmd.Module == nil {
		return nil, apperror.ErrInvalidInput
	}
	if cmd.Name != nil && *cmd.Name == "" {
		return nil, apperror.ErrInvalidInput
	}
	var mod domain.Module
	if cmd.Module != nil {
		mod = domain.Module(*cmd.Module)
		if !mod.IsValid() {
			return nil, apperror.ErrInvalidInput
		}
	}

	cat, err := uc.repo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}

	if cmd.Name != nil {
		cat.Name = *cmd.Name
	}
	if cmd.Color.Set {
		cat.Color = cmd.Color.Value
	}
	if cmd.Module != nil {
		cat.Module = mod
	}

	return uc.repo.Update(ctx, cat)
}

// ── Queries ───────────────────────────────────────────────

func (uc *CategoryUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Category, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *CategoryUseCase) List(ctx context.Context, module string) ([]*domain.Category, error) {
	if module == "" {
		return uc.repo.FindAll(ctx)
	}
	mod := domain.Module(module)
	if !mod.IsValid() {
		return nil, apperror.ErrInvalidInput
	}
	return uc.repo.FindByModule(ctx, mod)
}
