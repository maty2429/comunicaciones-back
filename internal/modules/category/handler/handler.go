package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"comunicaciones/internal/modules/category/app"
	"comunicaciones/internal/modules/category/domain"
	"comunicaciones/internal/platform/httputil"
	"comunicaciones/internal/shared/apperror"
	"github.com/google/uuid"
)

type Handler struct {
	uc *app.CategoryUseCase
}

func NewHandler(uc *app.CategoryUseCase) *Handler {
	return &Handler{uc: uc}
}

// ── response DTO ──────────────────────────────────────────

type categoryResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Color     *string   `json:"color,omitempty"`
	Module    string    `json:"module"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toResponse(c *domain.Category) categoryResponse {
	return categoryResponse{
		ID:        c.ID,
		Name:      c.Name,
		Color:     c.Color,
		Module:    string(c.Module),
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

// ── request bodies ────────────────────────────────────────

type createCategoryBody struct {
	Name   string  `json:"name"   validate:"required"`
	Color  *string `json:"color"  validate:"omitempty,hexcolor"`
	Module string  `json:"module" validate:"required,oneof=news banners bulletins protocols general"`
}

type updateCategoryBody struct {
	Name   *string
	Color  app.NullableStringPatch
	Module *string
}

// ── handlers ──────────────────────────────────────────────

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	module := r.URL.Query().Get("module")
	cats, err := h.uc.List(r.Context(), module)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	resp := make([]categoryResponse, len(cats))
	for i, c := range cats {
		resp[i] = toResponse(c)
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "id inválido")
		return
	}
	cat, err := h.uc.GetByID(r.Context(), id)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toResponse(cat))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var body createCategoryBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "JSON inválido")
		return
	}
	if err := httputil.Validate(body); err != nil {
		httputil.WriteValidationError(w, err)
		return
	}
	cat, err := h.uc.Create(r.Context(), app.CreateCategoryCmd{
		Name:   body.Name,
		Color:  body.Color,
		Module: body.Module,
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, toResponse(cat))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_ID", "id inválido")
		return
	}
	var body updateCategoryBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if errors.Is(err, apperror.ErrInvalidInput) {
			httputil.HandleError(w, err)
			return
		}
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "JSON inválido")
		return
	}
	if err := body.validate(); err != nil {
		httputil.WriteValidationError(w, err)
		return
	}
	cmd, err := body.toCommand(id)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	cat, err := h.uc.Update(r.Context(), cmd)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, toResponse(cat))
}

func (b updateCategoryBody) validate() error {
	return httputil.Validate(struct {
		Color  *string `validate:"omitempty,hexcolor"`
		Module *string `validate:"omitempty,oneof=news banners bulletins protocols general"`
	}{
		Color:  b.Color.Value,
		Module: b.Module,
	})
}

func (b updateCategoryBody) toCommand(id uuid.UUID) (app.UpdateCategoryCmd, error) {
	if b.Name == nil && !b.Color.Set && b.Module == nil {
		return app.UpdateCategoryCmd{}, apperror.ErrInvalidInput
	}
	return app.UpdateCategoryCmd{
		ID:     id,
		Name:   b.Name,
		Color:  b.Color,
		Module: b.Module,
	}, nil
}

func (b *updateCategoryBody) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for field, raw := range fields {
		switch field {
		case "name":
			value, err := decodePatchString(raw, false)
			if err != nil {
				return err
			}
			b.Name = value
		case "color":
			value, err := decodePatchString(raw, true)
			if err != nil {
				return err
			}
			b.Color = app.NullableStringPatch{Set: true, Value: value}
		case "module":
			value, err := decodePatchString(raw, false)
			if err != nil {
				return err
			}
			b.Module = value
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
