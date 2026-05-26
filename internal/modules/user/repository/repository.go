package repository

import (
	"context"
	"errors"
	"time"

	"comunicaciones/internal/modules/user/domain"
	"comunicaciones/internal/platform/httputil"
	"comunicaciones/internal/shared/apperror"
	"comunicaciones/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type userPostgresRepo struct {
	q *store.Queries
}

func New(q *store.Queries) domain.UserRepository {
	return &userPostgresRepo{q: q}
}

func (r *userPostgresRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	row, err := r.q.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return toUser(row), nil
}

func (r *userPostgresRepo) FindByRUT(ctx context.Context, rut string) (*domain.User, error) {
	row, err := r.q.GetUserByRUT(ctx, httputil.CleanRUT(rut))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return toUser(row), nil
}

func (r *userPostgresRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return toUser(row), nil
}

func (r *userPostgresRepo) FindAll(ctx context.Context) ([]*domain.User, error) {
	rows, err := r.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	users := make([]*domain.User, len(rows))
	for i, row := range rows {
		users[i] = toUser(row)
	}
	return users, nil
}

func (r *userPostgresRepo) Save(ctx context.Context, u *domain.User) (*domain.User, error) {
	row, err := r.q.CreateUser(ctx, store.CreateUserParams{
		Rut:          u.RUT,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		Department:   u.Department,
		JobTitle:     u.JobTitle,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperror.ErrConflict
		}
		return nil, err
	}
	return toUser(row), nil
}

func (r *userPostgresRepo) Update(ctx context.Context, u *domain.User) (*domain.User, error) {
	row, err := r.q.UpdateUser(ctx, store.UpdateUserParams{
		ID:         u.ID,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		Department: u.Department,
		JobTitle:   u.JobTitle,
		IsActive:   u.IsActive,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return toUser(row), nil
}

// ── helpers ───────────────────────────────────────────────

func toUser(s store.User) *domain.User {
	return &domain.User{
		ID:                 s.ID,
		RUT:                s.Rut,
		Email:              s.Email,
		PasswordHash:       s.PasswordHash,
		FirstName:          s.FirstName,
		LastName:           s.LastName,
		Department:         s.Department,
		JobTitle:           s.JobTitle,
		AvatarURL:          s.AvatarUrl,
		IsActive:           s.IsActive,
		MustChangePassword: s.MustChangePassword,
		PasswordChangedAt:  pgtimePtrOf(s.PasswordChangedAt),
		DeletedAt:          pgtimePtrOf(s.DeletedAt),
		CreatedAt:          s.CreatedAt,
		UpdatedAt:          s.UpdatedAt,
	}
}

func pgtimePtrOf(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
