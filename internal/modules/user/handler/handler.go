package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"comunicaciones/internal/modules/user/app"
	"comunicaciones/internal/modules/user/domain"
	"comunicaciones/internal/platform/httputil"
	"comunicaciones/internal/shared/apperror"
	"github.com/google/uuid"
)

type Handler struct {
	uc *app.UserUseCase
}

func NewHandler(uc *app.UserUseCase) *Handler {
	return &Handler{uc: uc}
}

// ── response DTO (nunca expone password_hash ni deleted_at) ──

type userResponse struct {
	ID         uuid.UUID `json:"id"`
	RUT        string    `json:"rut"`
	Email      string    `json:"email"`
	FullName   string    `json:"full_name"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Department *string   `json:"department,omitempty"`
	JobTitle   *string   `json:"job_title,omitempty"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func toResponse(u *domain.User) userResponse {
	return userResponse{
		ID:         u.ID,
		RUT:        u.RUT,
		Email:      u.Email,
		FullName:   u.FullName(),
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		Department: u.Department,
		JobTitle:   u.JobTitle,
		IsActive:   u.IsActive,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
	}
}

// ── request bodies ────────────────────────────────────────

type createUserBody struct {
	RUT        string  `json:"rut"        validate:"required,rut"`
	Email      string  `json:"email"      validate:"required,email"`
	Password   string  `json:"password"   validate:"required,min=6"`
	FirstName  string  `json:"first_name" validate:"required"`
	LastName   string  `json:"last_name"  validate:"required"`
	Department *string `json:"department"`
	JobTitle   *string `json:"job_title"`
}

type updateUserBody struct {
	FirstName  *string
	LastName   *string
	Department app.NullableStringPatch
	JobTitle   app.NullableStringPatch
	IsActive   *bool
}

// ── handlers ──────────────────────────────────────────────

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.uc.List(r.Context())
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	resp := make([]userResponse, len(users))
	for i, u := range users {
		resp[i] = toResponse(u)
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "id inválido")
		return
	}
	user, err := h.uc.GetByID(r.Context(), id)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toResponse(user))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var body createUserBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "JSON inválido")
		return
	}
	if err := httputil.Validate(body); err != nil {
		httputil.WriteValidationError(w, err)
		return
	}
	user, err := h.uc.Create(r.Context(), app.CreateUserCmd{
		RUT:        httputil.CleanRUT(body.RUT),
		Email:      body.Email,
		Password:   body.Password,
		FirstName:  body.FirstName,
		LastName:   body.LastName,
		Department: body.Department,
		JobTitle:   body.JobTitle,
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, toResponse(user))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "id inválido")
		return
	}
	var body updateUserBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if errors.Is(err, apperror.ErrInvalidInput) {
			httputil.HandleError(w, err)
			return
		}
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "JSON inválido")
		return
	}
	cmd, err := body.toCommand(id)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	user, err := h.uc.Update(r.Context(), cmd)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toResponse(user))
}

func (b updateUserBody) toCommand(id uuid.UUID) (app.UpdateUserCmd, error) {
	if b.FirstName == nil && b.LastName == nil && !b.Department.Set && !b.JobTitle.Set && b.IsActive == nil {
		return app.UpdateUserCmd{}, apperror.ErrInvalidInput
	}
	return app.UpdateUserCmd{
		ID:         id,
		FirstName:  b.FirstName,
		LastName:   b.LastName,
		Department: b.Department,
		JobTitle:   b.JobTitle,
		IsActive:   b.IsActive,
	}, nil
}

func (b *updateUserBody) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for field, raw := range fields {
		switch field {
		case "first_name":
			value, err := decodePatchString(raw, false)
			if err != nil {
				return err
			}
			b.FirstName = value
		case "last_name":
			value, err := decodePatchString(raw, false)
			if err != nil {
				return err
			}
			b.LastName = value
		case "department":
			value, err := decodePatchString(raw, true)
			if err != nil {
				return err
			}
			b.Department = app.NullableStringPatch{Set: true, Value: value}
		case "job_title":
			value, err := decodePatchString(raw, true)
			if err != nil {
				return err
			}
			b.JobTitle = app.NullableStringPatch{Set: true, Value: value}
		case "is_active":
			value, err := decodePatchBool(raw)
			if err != nil {
				return err
			}
			b.IsActive = value
		}
	}
	return nil
}

func decodePatchString(raw json.RawMessage, nullable bool) (*string, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		if nullable {
			return nil, nil
		}
		return nil, apperror.ErrInvalidInput
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, apperror.ErrInvalidInput
	}
	return &value, nil
}

func decodePatchBool(raw json.RawMessage) (*bool, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, apperror.ErrInvalidInput
	}
	var value bool
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, apperror.ErrInvalidInput
	}
	return &value, nil
}
