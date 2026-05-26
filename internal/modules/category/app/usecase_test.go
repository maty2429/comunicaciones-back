package app_test

import (
	"context"
	"testing"
	"time"

	"comunicaciones/internal/modules/category/app"
	"comunicaciones/internal/modules/category/domain"
	"comunicaciones/internal/shared/apperror"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ── mock repository ───────────────────────────────────────

type mockCategoryRepo struct {
	mock.Mock
}

func (m *mockCategoryRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Category, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Category), args.Error(1)
}

func (m *mockCategoryRepo) FindAll(ctx context.Context) ([]*domain.Category, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Category), args.Error(1)
}

func (m *mockCategoryRepo) FindByModule(ctx context.Context, module domain.Module) ([]*domain.Category, error) {
	args := m.Called(ctx, module)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Category), args.Error(1)
}

func (m *mockCategoryRepo) Save(ctx context.Context, c *domain.Category) (*domain.Category, error) {
	args := m.Called(ctx, c)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Category), args.Error(1)
}

func (m *mockCategoryRepo) Update(ctx context.Context, c *domain.Category) (*domain.Category, error) {
	args := m.Called(ctx, c)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Category), args.Error(1)
}

// ── helper ────────────────────────────────────────────────

func fakeCategory() *domain.Category {
	color := "#E63946"
	return &domain.Category{
		ID:        uuid.New(),
		Name:      "Urgencias",
		Color:     &color,
		Module:    domain.ModuleNews,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func stringPtr(v string) *string {
	return &v
}

// ── Create ────────────────────────────────────────────────

func TestCreate_OK(t *testing.T) {
	repo := &mockCategoryRepo{}
	saved := fakeCategory()
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Category")).Return(saved, nil)

	got, err := app.New(repo).Create(context.Background(), app.CreateCategoryCmd{
		Name:   "Urgencias",
		Module: "news",
	})

	require.NoError(t, err)
	assert.Equal(t, saved.ID, got.ID)
	repo.AssertExpectations(t)
}

func TestCreate_EmptyName(t *testing.T) {
	_, err := app.New(&mockCategoryRepo{}).Create(context.Background(), app.CreateCategoryCmd{
		Module: "news",
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestCreate_InvalidModule(t *testing.T) {
	_, err := app.New(&mockCategoryRepo{}).Create(context.Background(), app.CreateCategoryCmd{
		Name:   "Test",
		Module: "invalid-module",
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestCreate_EmptyModule(t *testing.T) {
	_, err := app.New(&mockCategoryRepo{}).Create(context.Background(), app.CreateCategoryCmd{
		Name:   "Test",
		Module: "",
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

// ── Update ────────────────────────────────────────────────

func TestUpdate_OK(t *testing.T) {
	repo := &mockCategoryRepo{}
	existing := fakeCategory()
	updated := fakeCategory()
	updated.Name = "General"

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Category")).Return(updated, nil)

	got, err := app.New(repo).Update(context.Background(), app.UpdateCategoryCmd{
		ID:   existing.ID,
		Name: stringPtr("General"),
	})

	require.NoError(t, err)
	assert.Equal(t, "General", got.Name)
	repo.AssertExpectations(t)
}

func TestUpdate_EmptyName(t *testing.T) {
	_, err := app.New(&mockCategoryRepo{}).Update(context.Background(), app.UpdateCategoryCmd{
		ID:   uuid.New(),
		Name: stringPtr(""),
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestUpdate_InvalidModule(t *testing.T) {
	_, err := app.New(&mockCategoryRepo{}).Update(context.Background(), app.UpdateCategoryCmd{
		ID:     uuid.New(),
		Module: stringPtr("invalid"),
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestUpdate_NoFields(t *testing.T) {
	_, err := app.New(&mockCategoryRepo{}).Update(context.Background(), app.UpdateCategoryCmd{
		ID: uuid.New(),
	})
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestUpdate_NullColorClearsValue(t *testing.T) {
	repo := &mockCategoryRepo{}
	existing := fakeCategory()
	updated := fakeCategory()
	updated.Color = nil

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.MatchedBy(func(c *domain.Category) bool {
		return c.Color == nil
	})).Return(updated, nil)

	got, err := app.New(repo).Update(context.Background(), app.UpdateCategoryCmd{
		ID: existing.ID,
		Color: app.NullableStringPatch{
			Set:   true,
			Value: nil,
		},
	})

	require.NoError(t, err)
	assert.Nil(t, got.Color)
	repo.AssertExpectations(t)
}

func TestUpdate_NotFound(t *testing.T) {
	repo := &mockCategoryRepo{}
	id := uuid.New()
	repo.On("FindByID", mock.Anything, id).Return(nil, apperror.ErrNotFound)

	_, err := app.New(repo).Update(context.Background(), app.UpdateCategoryCmd{
		ID:   id,
		Name: stringPtr("Test"),
	})

	assert.ErrorIs(t, err, apperror.ErrNotFound)
	repo.AssertExpectations(t)
}

// ── GetByID ───────────────────────────────────────────────

func TestGetByID_OK(t *testing.T) {
	repo := &mockCategoryRepo{}
	c := fakeCategory()
	repo.On("FindByID", mock.Anything, c.ID).Return(c, nil)

	got, err := app.New(repo).GetByID(context.Background(), c.ID)

	require.NoError(t, err)
	assert.Equal(t, c.ID, got.ID)
	repo.AssertExpectations(t)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &mockCategoryRepo{}
	id := uuid.New()
	repo.On("FindByID", mock.Anything, id).Return(nil, apperror.ErrNotFound)

	_, err := app.New(repo).GetByID(context.Background(), id)

	assert.ErrorIs(t, err, apperror.ErrNotFound)
	repo.AssertExpectations(t)
}

// ── List ──────────────────────────────────────────────────

func TestList_NoModule(t *testing.T) {
	repo := &mockCategoryRepo{}
	cats := []*domain.Category{fakeCategory(), fakeCategory()}
	repo.On("FindAll", mock.Anything).Return(cats, nil)

	got, err := app.New(repo).List(context.Background(), "")

	require.NoError(t, err)
	assert.Len(t, got, 2)
	repo.AssertExpectations(t)
}

func TestList_WithValidModule(t *testing.T) {
	repo := &mockCategoryRepo{}
	cats := []*domain.Category{fakeCategory()}
	repo.On("FindByModule", mock.Anything, domain.ModuleNews).Return(cats, nil)

	got, err := app.New(repo).List(context.Background(), "news")

	require.NoError(t, err)
	assert.Len(t, got, 1)
	repo.AssertExpectations(t)
}

func TestList_InvalidModule(t *testing.T) {
	_, err := app.New(&mockCategoryRepo{}).List(context.Background(), "invalid")
	assert.ErrorIs(t, err, apperror.ErrInvalidInput)
}
