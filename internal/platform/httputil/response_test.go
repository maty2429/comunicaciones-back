package httputil_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"comunicaciones/internal/platform/httputil"
	"comunicaciones/internal/shared/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// errorResp refleja el envelope {"error":{"code":"...","message":"..."}}
type errorResp struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// validationResp refleja el envelope con fields
type validationResp struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Fields  []struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"fields"`
	} `json:"error"`
}

// ── WriteJSON ─────────────────────────────────────────────

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	httputil.WriteJSON(w, http.StatusCreated, map[string]string{"key": "value"})

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var got map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
	assert.Equal(t, "value", got["key"])
}

// ── WriteError ────────────────────────────────────────────

func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()
	httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", "recurso no encontrado")

	assert.Equal(t, http.StatusNotFound, w.Code)

	var got errorResp
	require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
	assert.Equal(t, "NOT_FOUND", got.Error.Code)
	assert.Equal(t, "recurso no encontrado", got.Error.Message)
}

// ── WriteValidationError ──────────────────────────────────

func TestWriteValidationError_WithValidationErrors(t *testing.T) {
	type body struct {
		Email string `json:"email" validate:"required,email"`
	}
	err := httputil.Validate(body{Email: "not-an-email"})
	require.Error(t, err)

	w := httptest.NewRecorder()
	httputil.WriteValidationError(w, err)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	var got validationResp
	require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
	assert.Equal(t, "VALIDATION_ERROR", got.Error.Code)
	require.NotEmpty(t, got.Error.Fields)
	assert.Equal(t, "email", got.Error.Fields[0].Field)
}

func TestWriteValidationError_FallbackError(t *testing.T) {
	w := httptest.NewRecorder()
	httputil.WriteValidationError(w, errors.New("generic error"))

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	var got errorResp
	require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
	assert.Equal(t, "VALIDATION_ERROR", got.Error.Code)
}

// ── HandleError ───────────────────────────────────────────

func TestHandleError(t *testing.T) {
	cases := []struct {
		err            error
		expectedStatus int
		expectedCode   string
	}{
		{apperror.ErrNotFound, http.StatusNotFound, "NOT_FOUND"},
		{apperror.ErrConflict, http.StatusConflict, "CONFLICT"},
		{apperror.ErrInvalidInput, http.StatusUnprocessableEntity, "INVALID_INPUT"},
		{apperror.ErrUnauthorized, http.StatusUnauthorized, "UNAUTHORIZED"},
		{apperror.ErrForbidden, http.StatusForbidden, "FORBIDDEN"},
		{errors.New("algo inesperado"), http.StatusInternalServerError, "INTERNAL_ERROR"},
	}

	for _, tc := range cases {
		t.Run(tc.expectedCode, func(t *testing.T) {
			w := httptest.NewRecorder()
			httputil.HandleError(w, tc.err)

			assert.Equal(t, tc.expectedStatus, w.Code)

			var got errorResp
			require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
			assert.Equal(t, tc.expectedCode, got.Error.Code)
		})
	}
}

// ── Validate ──────────────────────────────────────────────

type sampleBody struct {
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
}

func TestValidate_OK(t *testing.T) {
	err := httputil.Validate(sampleBody{Name: "Juan", Email: "juan@example.com"})
	assert.NoError(t, err)
}

func TestValidate_MissingRequired(t *testing.T) {
	err := httputil.Validate(sampleBody{Email: "juan@example.com"})
	assert.Error(t, err)
}

func TestValidate_InvalidEmail(t *testing.T) {
	err := httputil.Validate(sampleBody{Name: "Juan", Email: "no-es-email"})
	assert.Error(t, err)
}

// ── ValidateRUT ───────────────────────────────────────────

func TestValidateRUT(t *testing.T) {
	cases := []struct {
		rut   string
		valid bool
	}{
		{"12345678-5", true},
		{"76354771-k", true},
		{"76354771-K", true},  // mayúscula aceptada
		{"1-9", true},
		{"12345678-0", false}, // dígito verificador incorrecto
		{"bad-rut", false},
		{"", false},
		{"abc-1", false},
		{"12345678", false},   // sin guion
	}

	for _, tc := range cases {
		t.Run(tc.rut, func(t *testing.T) {
			assert.Equal(t, tc.valid, httputil.ValidateRUT(tc.rut))
		})
	}
}

// ── CleanRUT ──────────────────────────────────────────────

func TestCleanRUT(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"12.345.678-5", "12345678-5"},
		{"12345678-5", "12345678-5"},
		{"123456785", "12345678-5"},
		{"76354771K", "76354771-k"},
		{"76.354.771-K", "76354771-k"},
		{"1", "1"},           // menos de 2 chars: devuelve el original
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			assert.Equal(t, tc.expected, httputil.CleanRUT(tc.input))
		})
	}
}

// ── Validate con tag rut ──────────────────────────────────

type rutBody struct {
	RUT string `validate:"required,rut"`
}

func TestValidate_ValidRUT(t *testing.T) {
	err := httputil.Validate(rutBody{RUT: "12345678-5"})
	assert.NoError(t, err)
}

func TestValidate_InvalidRUT(t *testing.T) {
	err := httputil.Validate(rutBody{RUT: "12345678-0"})
	assert.Error(t, err)
}

// ── fieldMessage — cobertura de tags adicionales ──────────

func TestFieldMessage_Tags(t *testing.T) {
	cases := []struct {
		name     string
		input    any
		contains string
	}{
		{
			name: "min",
			input: struct {
				Pass string `json:"pass" validate:"required,min=8"`
			}{Pass: "abc"},
			contains: "8",
		},
		{
			name: "max",
			input: struct {
				Name string `json:"name" validate:"required,max=3"`
			}{Name: "Toolong"},
			contains: "3",
		},
		{
			name: "oneof",
			input: struct {
				Role string `json:"role" validate:"required,oneof=admin user"`
			}{Role: "superuser"},
			contains: "admin",
		},
		{
			name: "hexcolor",
			input: struct {
				Color string `json:"color" validate:"required,hexcolor"`
			}{Color: "notacolor"},
			contains: "#",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := httputil.Validate(tc.input)
			require.Error(t, err)

			w := httptest.NewRecorder()
			httputil.WriteValidationError(w, err)
			assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

			var got validationResp
			require.NoError(t, json.NewDecoder(w.Body).Decode(&got))
			require.NotEmpty(t, got.Error.Fields)
			assert.Contains(t, got.Error.Fields[0].Message, tc.contains)
		})
	}
}
