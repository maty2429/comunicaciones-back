package app

import (
	"context"
	"errors"

	"comunicaciones/internal/modules/user/domain"
	"comunicaciones/internal/shared/apperror"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserUseCase struct {
	repo domain.UserRepository
}

func New(repo domain.UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

// ── Commands ──────────────────────────────────────────────

func (uc *UserUseCase) Create(ctx context.Context, cmd CreateUserCmd) (*domain.User, error) {
	if cmd.RUT == "" || cmd.Email == "" || cmd.Password == "" || cmd.FirstName == "" || cmd.LastName == "" {
		return nil, apperror.ErrInvalidInput
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cmd.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		RUT:          cmd.RUT,
		Email:        cmd.Email,
		PasswordHash: string(hash),
		FirstName:    cmd.FirstName,
		LastName:     cmd.LastName,
		Department:   cmd.Department,
		JobTitle:     cmd.JobTitle,
		IsActive:     true,
	}

	saved, err := uc.repo.Save(ctx, user)
	if err != nil {
		if errors.Is(err, apperror.ErrConflict) {
			return nil, apperror.ErrConflict
		}
		return nil, err
	}
	return saved, nil
}

func (uc *UserUseCase) Update(ctx context.Context, cmd UpdateUserCmd) (*domain.User, error) {
	if cmd.FirstName == nil && cmd.LastName == nil && !cmd.Department.Set && !cmd.JobTitle.Set && cmd.IsActive == nil {
		return nil, apperror.ErrInvalidInput
	}
	if cmd.FirstName != nil && *cmd.FirstName == "" {
		return nil, apperror.ErrInvalidInput
	}
	if cmd.LastName != nil && *cmd.LastName == "" {
		return nil, apperror.ErrInvalidInput
	}

	user, err := uc.repo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}

	if cmd.FirstName != nil {
		user.FirstName = *cmd.FirstName
	}
	if cmd.LastName != nil {
		user.LastName = *cmd.LastName
	}
	if cmd.Department.Set {
		user.Department = cmd.Department.Value
	}
	if cmd.JobTitle.Set {
		user.JobTitle = cmd.JobTitle.Value
	}
	if cmd.IsActive != nil {
		user.IsActive = *cmd.IsActive
	}

	return uc.repo.Update(ctx, user)
}

// ── Queries ───────────────────────────────────────────────

func (uc *UserUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *UserUseCase) List(ctx context.Context) ([]*domain.User, error) {
	return uc.repo.FindAll(ctx)
}
