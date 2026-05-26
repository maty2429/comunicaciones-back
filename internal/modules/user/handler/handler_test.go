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

	userapp "comunicaciones/internal/modules/user/app"
	"comunicaciones/internal/modules/user/domain"
	"comunicaciones/internal/modules/user/handler"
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

// ── helpers ───────────────────────────────────────────────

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

func newHandler(repo domain.UserRepository) *handler.Handler {
	return handler.NewHandler(userapp.New(repo))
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
	repo := &mockUserRepo{}
	u := fakeUser()
	repo.On("FindAll", mock.Anything).Return([]*domain.User{u}, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	newHandler(repo).List(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	var got []map[string]any
	decodeJSON(t, w, &got)
	require.Len(t, got, 1)
	assert.Equal(t, u.Email, got[0]["email"])
	assert.Equal(t, u.RUT, got[0]["rut"])
	_, hasPasswordHash := got[0]["password_hash"]
	assert.False(t, hasPasswordHash, "password_hash no debe exponerse")
}

func TestList_Empty_200(t *testing.T) {
	repo := &mockUserRepo{}
	repo.On("FindAll", mock.Anything).Return([]*domain.User{}, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	newHandler(repo).List(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	var got []any
	decodeJSON(t, w, &got)
	assert.Empty(t, got)
}

// ── Get ──────────────────────────────────────────────────

func TestGet_200(t *testing.T) {
	repo := &mockUserRepo{}
	u := fakeUser()
	repo.On("FindByID", mock.Anything, u.ID).Return(u, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/users/"+u.ID.String(), nil)
	r.SetPathValue("id", u.ID.String())
	newHandler(repo).Get(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	var got map[string]any
	decodeJSON(t, w, &got)
	assert.Equal(t, u.ID.String(), got["id"])
	assert.Equal(t, u.Email, got["email"])
}

func TestGet_InvalidUUID_400(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/users/not-a-uuid", nil)
	r.SetPathValue("id", "not-a-uuid")
	newHandler(&mockUserRepo{}).Get(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_ID", errorCode(t, w))
}

func TestGet_NotFound_404(t *testing.T) {
	repo := &mockUserRepo{}
	id := uuid.New()
	repo.On("FindByID", mock.Anything, id).Return(nil, apperror.ErrNotFound)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/users/"+id.String(), nil)
	r.SetPathValue("id", id.String())
	newHandler(repo).Get(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "NOT_FOUND", errorCode(t, w))
}

// ── Create ───────────────────────────────────────────────

func TestCreate_201(t *testing.T) {
	repo := &mockUserRepo{}
	saved := fakeUser()
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.User")).Return(saved, nil)

	body := `{"rut":"12345678-5","email":"ana@example.com","password":"secret123","first_name":"Ana","last_name":"González"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	newHandler(repo).Create(w, r)

	assert.Equal(t, http.StatusCreated, w.Code)
	var got map[string]any
	decodeJSON(t, w, &got)
	assert.Equal(t, saved.Email, got["email"])
	_, hasPasswordHash := got["password_hash"]
	assert.False(t, hasPasswordHash, "password_hash no debe exponerse")
	repo.AssertExpectations(t)
}

func TestCreate_InvalidJSON_400(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader("{invalid"))
	newHandler(&mockUserRepo{}).Create(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_JSON", errorCode(t, w))
}

func TestCreate_MissingFields_422(t *testing.T) {
	body := `{"rut":"12345678-5"}` // falta email, password, first_name, last_name
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	newHandler(&mockUserRepo{}).Create(w, r)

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

func TestCreate_InvalidEmail_422(t *testing.T) {
	body := `{"rut":"12345678-5","email":"no-es-email","password":"secret123","first_name":"Ana","last_name":"González"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(body))
	newHandler(&mockUserRepo{}).Create(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "VALIDATION_ERROR", errorCode(t, w))
}

func TestCreate_ShortPassword_422(t *testing.T) {
	body := `{"rut":"12345678-5","email":"ana@example.com","password":"abc","first_name":"Ana","last_name":"González"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(body))
	newHandler(&mockUserRepo{}).Create(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "VALIDATION_ERROR", errorCode(t, w))
}

func TestCreate_Conflict_409(t *testing.T) {
	repo := &mockUserRepo{}
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil, apperror.ErrConflict)

	body := `{"rut":"12345678-5","email":"ana@example.com","password":"secret123","first_name":"Ana","last_name":"González"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(body))
	newHandler(repo).Create(w, r)

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Equal(t, "CONFLICT", errorCode(t, w))
}

// ── Update ───────────────────────────────────────────────

func TestUpdate_200(t *testing.T) {
	repo := &mockUserRepo{}
	existing := fakeUser()
	updated := fakeUser()
	updated.FirstName = "Mario"

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.User")).Return(updated, nil)

	body := `{"first_name":"Mario","last_name":"González","is_active":true}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+existing.ID.String(), strings.NewReader(body))
	r.SetPathValue("id", existing.ID.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	repo.AssertExpectations(t)
}

func TestUpdate_AllowsIsActiveFalse_200(t *testing.T) {
	repo := &mockUserRepo{}
	existing := fakeUser()
	updated := fakeUser()
	updated.IsActive = false

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return !u.IsActive && u.FirstName == existing.FirstName && u.LastName == existing.LastName
	})).Return(updated, nil)

	body := `{"is_active":false}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+existing.ID.String(), strings.NewReader(body))
	r.SetPathValue("id", existing.ID.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	repo.AssertExpectations(t)
}

func TestUpdate_InvalidUUID_400(t *testing.T) {
	body := `{"first_name":"Mario"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/bad-id", strings.NewReader(body))
	r.SetPathValue("id", "bad-id")
	newHandler(&mockUserRepo{}).Update(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_ID", errorCode(t, w))
}

func TestUpdate_EmptyFirstName_422(t *testing.T) {
	id := uuid.New()
	body := `{"first_name":"","is_active":true}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockUserRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "INVALID_INPUT", errorCode(t, w))
}

func TestUpdate_EmptyBody_422(t *testing.T) {
	id := uuid.New()
	body := `{}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockUserRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "INVALID_INPUT", errorCode(t, w))
}

func TestUpdate_NullDepartment_200(t *testing.T) {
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

	body := `{"department":null}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+existing.ID.String(), strings.NewReader(body))
	r.SetPathValue("id", existing.ID.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	repo.AssertExpectations(t)
}

func TestUpdate_NotFound_404(t *testing.T) {
	repo := &mockUserRepo{}
	id := uuid.New()
	repo.On("FindByID", mock.Anything, id).Return(nil, apperror.ErrNotFound)

	body := `{"first_name":"Mario","last_name":"González","is_active":true}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "NOT_FOUND", errorCode(t, w))
}

func TestUpdate_InvalidJSON_400(t *testing.T) {
	id := uuid.New()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+id.String(), strings.NewReader("{bad"))
	r.SetPathValue("id", id.String())
	newHandler(&mockUserRepo{}).Update(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_JSON", errorCode(t, w))
}

func TestUpdate_NullFirstName_422(t *testing.T) {
	// first_name no es nullable — enviar null debe rechazarse
	id := uuid.New()
	body := `{"first_name":null}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockUserRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "INVALID_INPUT", errorCode(t, w))
}

func TestUpdate_NullIsActive_422(t *testing.T) {
	// is_active no es nullable — enviar null debe rechazarse
	id := uuid.New()
	body := `{"is_active":null}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+id.String(), strings.NewReader(body))
	r.SetPathValue("id", id.String())
	newHandler(&mockUserRepo{}).Update(w, r)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "INVALID_INPUT", errorCode(t, w))
}

func TestUpdate_LastName_200(t *testing.T) {
	repo := &mockUserRepo{}
	existing := fakeUser()
	updated := fakeUser()
	updated.LastName = "Pérez"

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.LastName == "Pérez"
	})).Return(updated, nil)

	body := `{"last_name":"Pérez"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+existing.ID.String(), strings.NewReader(body))
	r.SetPathValue("id", existing.ID.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	repo.AssertExpectations(t)
}

func TestUpdate_JobTitle_200(t *testing.T) {
	repo := &mockUserRepo{}
	existing := fakeUser()
	title := "Enfermero"
	updated := fakeUser()
	updated.JobTitle = &title

	repo.On("FindByID", mock.Anything, existing.ID).Return(existing, nil)
	repo.On("Update", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.JobTitle != nil && *u.JobTitle == "Enfermero"
	})).Return(updated, nil)

	body := `{"job_title":"Enfermero"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+existing.ID.String(), strings.NewReader(body))
	r.SetPathValue("id", existing.ID.String())
	newHandler(repo).Update(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	repo.AssertExpectations(t)
}

func TestList_RepoError_500(t *testing.T) {
	repo := &mockUserRepo{}
	repo.On("FindAll", mock.Anything).Return(nil, errors.New("db down"))

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	newHandler(repo).List(w, r)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "INTERNAL_ERROR", errorCode(t, w))
}
