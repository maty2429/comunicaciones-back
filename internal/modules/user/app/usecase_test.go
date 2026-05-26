package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"comunicaciones/internal/modules/user/app"
	"comunicaciones/internal/modules/user/domain"
	"comunicaciones/internal/shared/apperror"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ── mock repository ───────────────────────────────────────

type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepo) FindByRUT(ctx context.Context, rut string) (*domain.User, error) {
	args := m.Called(ctx, rut)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepo) FindAll(ctx context.Context) ([]*domain.User, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.User), args.Error(1)
}

func (m *mockUserRepo) Save(ctx context.Context, u *domain.User) (*domain.User, error) {
	args := m.Called(ctx, u)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepo) Update(ctx context.Context, u *domain.User) (*domain.User, error) {
	args := m.Called(ctx, u)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

// ── helper ────────────────────────────────────────────────

func fakeUser() *domain.User {
	return &domain.User{
		ID:        uuid.New(),
		RUT:       "12345678-5",
		Email:     "ana@example.com",
		FirstName: "Ana",
		LastName:  "González",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func validCreateCmd() app.CreateUserCmd {
	return app.CreateUserCmd{
		RUT:       "12345678-5",
		Email:     "ana@example.com",
		Password:  "secret123",
		FirstName: "Ana",
		LastName:  "González",
	}
}

func stringPtr(v string) *string {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

// ── Create ────────────────────────────────────────────────

func TestCreate_OK(t *testing.T) {
	repo := &mockUserRepo{}
	saved := fakeUser()
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.User")).Return(saved, nil)

	got, err := app.New(repo).Create(context.Background(), validCreateCmd())

	require.NoError(t, err)
	assert.Equal(t, saved.ID, got.ID)
	repo.AssertExpectations(t)
}

func TestCreate_EmptyRUT(t *testing.T) {
	cmd := validCreateCmd()
	cmd.RUT = ""
	_, err := app.New(&mockUserRepo{}).Create(context.Background(), cmd)
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestCreate_EmptyEmail(t *testing.T) {
	cmd := validCreateCmd()
	cmd.Email = ""
	_, err := app.New(&mockUserRepo{}).Create(context.Background(), cmd)
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestCreate_EmptyPassword(t *testing.T) {
	cmd := validCreateCmd()
	cmd.Password = ""
	_, err := app.New(&mockUserRepo{}).Create(context.Background(), cmd)
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestCreate_EmptyFirstName(t *testing.T) {
	cmd := validCreateCmd()
	cmd.FirstName = ""
	_, err := app.New(&mockUserRepo{}).Create(context.Background(), cmd)
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestCreate_EmptyLastName(t *testing.T) {
	cmd := validCreateCmd()
	cmd.LastName = ""
	_, err := app.New(&mockUserRepo{}).Create(context.Background(), cmd)
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestCreate_RepoConflict(t *testing.T) {
	repo := &mockUserRepo{}
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil, apperror.ErrConflict)

	_, err := app.New(repo).Create(context.Background(), validCreateCmd())

	assert.ErrorIs(t, err, apperror.ErrConflict)
	repo.AssertExpectations(t)
}

func TestCreate_RepoUnexpectedError(t *testing.T) {
	repo := &mockUserRepo{}
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil, errors.New("db down"))

	_, err := app.New(repo).Create(context.Background(), validCreateCmd())

	assert.Error(t, err)
	assert.False(t, errors.Is(err, apperror.ErrConflict))
	repo.AssertExpectations(t)
}

func TestCreate_PasswordIsHashed(t *testing.T) {
	repo := &mockUserRepo{}
	repo.On("Save", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		// la contraseña guardada NO debe ser el texto plano
		return u.PasswordHash != "secret123" && u.PasswordHash != ""
	})).Return(fakeUser(), nil)

	_, err := app.New(repo).Create(context.Background(), validCreateCmd())
	require.NoError(t, err)
	repo.AssertExpectations(t)
}

// ── Update ────────────────────────────────────────────────

func TestUpdate_OK(t *testing.T) {
	repo := &mockUserRepo{}
	existing := fakeUser()
	updated := fakeUser()
	updated.FirstName = "Mario"

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.User")).Return(updated, nil)

	got, err := app.New(repo).Update(context.Background(), app.UpdateUserCmd{
		ID:        existing.ID,
		FirstName: stringPtr("Mario"),
		IsActive:  boolPtr(true),
	})

	require.NoError(t, err)
	assert.Equal(t, "Mario", got.FirstName)
	repo.AssertExpectations(t)
}

func TestUpdate_EmptyFirstName(t *testing.T) {
	_, err := app.New(&mockUserRepo{}).Update(context.Background(), app.UpdateUserCmd{
		ID:        uuid.New(),
		FirstName: stringPtr(""),
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestUpdate_EmptyLastName(t *testing.T) {
	_, err := app.New(&mockUserRepo{}).Update(context.Background(), app.UpdateUserCmd{
		ID:       uuid.New(),
		LastName: stringPtr(""),
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestUpdate_NoFields(t *testing.T) {
	_, err := app.New(&mockUserRepo{}).Update(context.Background(), app.UpdateUserCmd{
		ID: uuid.New(),
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestUpdate_NullableFieldClearsValue(t *testing.T) {
	repo := &mockUserRepo{}
	existing := fakeUser()
	dept := "Urgencias"
	existing.Department = &dept
	updated := fakeUser()
	updated.Department = nil

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.Department == nil
	})).Return(updated, nil)

	got, err := app.New(repo).Update(context.Background(), app.UpdateUserCmd{
		ID: existing.ID,
		Department: app.NullableStringPatch{
			Set:   true,
			Value: nil,
		},
	})

	require.NoError(t, err)
	assert.Nil(t, got.Department)
	repo.AssertExpectations(t)
}

func TestUpdate_NotFound(t *testing.T) {
	repo := &mockUserRepo{}
	id := uuid.New()
	repo.On("FindByID", mock.Anything, id).Return(nil, apperror.ErrNotFound)

	_, err := app.New(repo).Update(context.Background(), app.UpdateUserCmd{
		ID:        id,
		FirstName: stringPtr("Ana"),
	})

	assert.ErrorIs(t, err, apperror.ErrNotFound)
	repo.AssertExpectations(t)
}

func TestUpdate_RepoUpdateError(t *testing.T) {
	repo := &mockUserRepo{}
	existing := fakeUser()
	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil, errors.New("db down"))

	_, err := app.New(repo).Update(context.Background(), app.UpdateUserCmd{
		ID:        existing.ID,
		FirstName: stringPtr("Mario"),
	})

	assert.Error(t, err)
	repo.AssertExpectations(t)
}

// ── GetByID ───────────────────────────────────────────────

func TestGetByID_OK(t *testing.T) {
	repo := &mockUserRepo{}
	u := fakeUser()
	repo.On("FindByID", mock.Anything, u.ID).Return(u, nil)

	got, err := app.New(repo).GetByID(context.Background(), u.ID)

	require.NoError(t, err)
	assert.Equal(t, u.ID, got.ID)
	repo.AssertExpectations(t)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &mockUserRepo{}
	id := uuid.New()
	repo.On("FindByID", mock.Anything, id).Return(nil, apperror.ErrNotFound)

	_, err := app.New(repo).GetByID(context.Background(), id)

	assert.ErrorIs(t, err, apperror.ErrNotFound)
	repo.AssertExpectations(t)
}

// ── List ──────────────────────────────────────────────────

func TestList_OK(t *testing.T) {
	repo := &mockUserRepo{}
	users := []*domain.User{fakeUser(), fakeUser()}
	repo.On("FindAll", mock.Anything).Return(users, nil)

	got, err := app.New(repo).List(context.Background())

	require.NoError(t, err)
	assert.Len(t, got, 2)
	repo.AssertExpectations(t)
}

func TestList_Empty(t *testing.T) {
	repo := &mockUserRepo{}
	repo.On("FindAll", mock.Anything).Return([]*domain.User{}, nil)

	got, err := app.New(repo).List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, got)
	repo.AssertExpectations(t)
}
