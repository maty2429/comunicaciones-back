package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	categoryapp "comunicaciones/internal/modules/category/app"
	"comunicaciones/internal/modules/category/domain"
	"comunicaciones/internal/modules/category/handler"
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

// ── helpers ───────────────────────────────────────────────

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

func newHandler(repo domain.CategoryRepository) *handler.Handler {
	return handler.NewHandler(categoryapp.New(repo))
}

func decodeJSON(t *testing.T, w *httptest.ResponseRecorder, dst any) {
	t.Helper()
	require.NoError(t, json.NewDecoder(w.Body).Decode(dst))
}

// errorCode extrae el code del envelope {"error":{"code":"..."}}
func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var got struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decodeJSON(t, w, &got)
	return got.Error.Code
}

// ── List ─────────────────────────────────────────────────

func TestList_200(t *testing.T) {
	repo := &mockCategoryRepo{}
	c := fakeCategory()
	repo.On("FindAll", mock.Anything).Return([]*domain.Category{c}, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	newHandler(repo).List(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	var got []map[string]any
	decodeJSON(t, w, &got)
	require.Len(t, got, 1)
	assert.Equal(t, c.Name, got[0]["name"])
	assert.Equal(t, "news", got[0]["module"])
}

func TestList_WithModuleFilter_200(t *testing.T) {
	repo := &mockCategoryRepo{}
	c := fakeCategory()
	repo.On("FindByModule", mock.Anything, domain.ModuleNews).Return([]*domain.Category{c}, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/categories?module=news", nil)
	newHandler(repo).List(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	var got []map[string]any
	decodeJSON(t, w, &got)
	assert.Len(t, got, 1)
	repo.AssertExpectations(t)
}

func TestList_InvalidModule_422(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/categories?module=invalid", nil)
	newHandler(&mockCategoryRepo{}).List(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestList_Empty_200(t *testing.T) {
	repo := &mockCategoryRepo{}
	repo.On("FindAll", mock.Anything).Return([]*domain.Category{}, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	newHandler(repo).List(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	var got []any
	decodeJSON(t, w, &got)
	assert.Empty(t, got)
}

// ── Get ──────────────────────────────────────────────────

func TestGet_200(t *testing.T) {
	repo := &mockCategoryRepo{}
	c := fakeCategory()
	repo.On("FindByID", mock.Anything, c.ID).Return(c, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/categories/"+c.ID.String(), nil)
	r.SetPathValue("id", c.ID.String())
	newHandler(repo).Get(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	var got map[string]any
	decodeJSON(t, w, &got)
	assert.Equal(t, c.ID.String(), got["id"])
	assert.Equal(t, c.Name, got["name"])
}

func TestGet_InvalidUUID_400(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/categories/bad-id", nil)
	r.SetPathValue("id", "bad-id")
	newHandler(&mockCategoryRepo{}).Get(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_ID", errorCode(t, w))
}

func TestGet_NotFound_404(t *testing.T) {
	repo := &mockCategoryRepo{}
	id := uuid.New()
	repo.On("FindByID", mock.Anything, id).Return(nil, apperror.ErrNotFound)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/categories/"+id.String(), nil)
	r.SetPathValue("id", id.String())
	newHandler(repo).Get(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "NOT_FOUND", errorCode(t, w))
}

// ── Create ───────────────────────────────────────────────

func TestCreate_201(t *testing.T) {
	repo := &mockCategoryRepo{}
	saved := fakeCategory()
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Category")).Return(saved, nil)

	body := `{"name":"Urgencias","color":"#E63946","module":"news"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	newHandler(repo).Create(w, r)

	assert.Equal(t, http.StatusCreated, w.Code)
	var got map[string]any
	decodeJSON(t, w, &got)
	assert.Equal(t, saved.Name, got["name"])
	assert.Equal(t, "news", got["module"])
	repo.AssertExpectations(t)
}

func TestCreate_NoName_422(t *testing.T) {
	body := `{"module":"news"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader(body))
	newHandler(&mockCategoryRepo{}).Create(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	var got struct {
		Error struct {
			Code   string `json:"code"`
			Fields []any  `json:"fields"`
		} `json:"error"`
	}
	decodeJSON(t, w, &got)
	assert.Equal(t, "VALIDATION_ERROR", got.Error.Code)
	assert.NotEmpty(t, got.Error.Fields)
}

func TestCreate_InvalidModule_422(t *testing.T) {
	body := `{"name":"Test","module":"invalid-module"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader(body))
	newHandler(&mockCategoryRepo{}).Create(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "VALIDATION_ERROR", errorCode(t, w))
}

func TestCreate_InvalidHexColor_422(t *testing.T) {
	body := `{"name":"Test","color":"not-a-color","module":"news"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader(body))
	newHandler(&mockCategoryRepo{}).Create(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "VALIDATION_ERROR", errorCode(t, w))
}

func TestCreate_InvalidJSON_400(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader("{bad"))
	newHandler(&mockCategoryRepo{}).Create(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_JSON", errorCode(t, w))
}

// ── Update ───────────────────────────────────────────────

func TestUpdate_200(t *testing.T) {
	repo := &mockCategoryRepo{}
	existing := fakeCategory()
	updated := fakeCategory()
	updated.Name = "General"

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Category")).Return(updated, nil)

	body := `{"name":"General"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+existing.ID.String(), strings.NewReader(body))
	r.SetPathValue("id", existing.ID.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	repo.AssertExpectations(t)
}

func TestUpdate_InvalidUUID_400(t *testing.T) {
	body := `{"name":"Test"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/bad-id", strings.NewReader(body))
	r.SetPathValue("id", "bad-id")
	newHandler(&mockCategoryRepo{}).Update(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_ID", errorCode(t, w))
}

func TestUpdate_EmptyName_422(t *testing.T) {
	id := uuid.New()
	body := `{"name":""}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockCategoryRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "INVALID_INPUT", errorCode(t, w))
}

func TestUpdate_EmptyBody_422(t *testing.T) {
	id := uuid.New()
	body := `{}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockCategoryRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "INVALID_INPUT", errorCode(t, w))
}

func TestUpdate_InvalidModule_422(t *testing.T) {
	id := uuid.New()
	body := `{"module":"invalid"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockCategoryRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "VALIDATION_ERROR", errorCode(t, w))
}

func TestUpdate_NullColor_200(t *testing.T) {
	repo := &mockCategoryRepo{}
	existing := fakeCategory()
	updated := fakeCategory()
	updated.Color = nil

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.MatchedBy(func(c *domain.Category) bool {
		return c.Color == nil
	})).Return(updated, nil)

	body := `{"color":null}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+existing.ID.String(), strings.NewReader(body))
	r.SetPathValue("id", existing.ID.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	repo.AssertExpectations(t)
}

func TestUpdate_NotFound_404(t *testing.T) {
	repo := &mockCategoryRepo{}
	id := uuid.New()
	repo.On("FindByID", mock.Anything, id).Return(nil, apperror.ErrNotFound)

	body := `{"name":"Test"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "NOT_FOUND", errorCode(t, w))
}

func TestUpdate_InvalidJSON_400(t *testing.T) {
	id := uuid.New()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+id.String(), strings.NewReader("{bad"))
	r.SetPathValue("id", id.String())
	newHandler(&mockCategoryRepo{}).Update(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_JSON", errorCode(t, w))
}

func TestUpdate_NullName_422(t *testing.T) {
	// name no es nullable — enviar null debe rechazarse
	id := uuid.New()
	body := `{"name":null}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockCategoryRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "INVALID_INPUT", errorCode(t, w))
}

func TestUpdate_InvalidHexColorInUpdate_422(t *testing.T) {
	// color con valor no-hexadecimal en PATCH debe rechazarse en validate()
	id := uuid.New()
	body := `{"color":"not-hex"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockCategoryRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "VALIDATION_ERROR", errorCode(t, w))
}

func TestUpdate_Module_200(t *testing.T) {
	repo := &mockCategoryRepo{}
	existing := fakeCategory()
	updated := fakeCategory()
	updated.Module = domain.ModuleBulletins

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.MatchedBy(func(c *domain.Category) bool {
		return c.Module == domain.ModuleBulletins
	})).Return(updated, nil)

	body := `{"module":"bulletins"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/categories/"+existing.ID.String(), strings.NewReader(body))
	r.SetPathValue("id", existing.ID.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	repo.AssertExpectations(t)
}

func TestCreate_RepoError_500(t *testing.T) {
	repo := &mockCategoryRepo{}
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Category")).Return(nil, errors.New("db down"))

	body := `{"name":"Urgencias","module":"news"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	newHandler(repo).Create(w, r)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "INTERNAL_ERROR", errorCode(t, w))
}
