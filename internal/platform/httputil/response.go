package httputil

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"comunicaciones/internal/shared/apperror"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	// usa el nombre del tag json como nombre de campo en los errores
	validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// registrar validador personalizado para RUT chileno
	validate.RegisterValidation("rut", func(fl validator.FieldLevel) bool {
		return ValidateRUT(fl.Field().String())
	})
}

// Validate valida cualquier struct con tags `validate`.
func Validate(v any) error {
	return validate.Struct(v)
}

// ── tipos de respuesta de error ───────────────────────────

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type validationErrorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []fieldError `json:"fields"`
}

type validationErrorEnvelope struct {
	Error validationErrorBody `json:"error"`
}

// ── helpers públicos ──────────────────────────────────────

// WriteJSON escribe la respuesta en éxito — formato directo, sin envelope.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// WriteError escribe un error con code y message dentro de un envelope "error".
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, errorEnvelope{
		Error: errorBody{
			Code:    code,
			Message: message,
		},
	})
}

// WriteValidationError escribe un 422 con code, message y fields envuelto en "error".
// Espera el error que devuelve Validate().
func WriteValidationError(w http.ResponseWriter, err error) {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "datos inválidos")
		return
	}
	fields := make([]fieldError, len(ve))
	for i, fe := range ve {
		fields[i] = fieldError{
			Field:   fe.Field(),
			Message: fieldMessage(fe),
		}
	}
	WriteJSON(w, http.StatusUnprocessableEntity, validationErrorEnvelope{
		Error: validationErrorBody{
			Code:    "VALIDATION_ERROR",
			Message: "datos inválidos",
			Fields:  fields,
		},
	})
}

// HandleError traduce errores de la capa app a respuestas HTTP.
func HandleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperror.ErrNotFound):
		WriteError(w, http.StatusNotFound, "NOT_FOUND", "recurso no encontrado")
	case errors.Is(err, apperror.ErrConflict):
		WriteError(w, http.StatusConflict, "CONFLICT", "el recurso ya existe")
	case errors.Is(err, apperror.ErrInvalidInput):
		WriteError(w, http.StatusUnprocessableEntity, "INVALID_INPUT", "datos inválidos")
	case errors.Is(err, apperror.ErrUnauthorized):
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "no autorizado")
	case errors.Is(err, apperror.ErrForbidden):
		WriteError(w, http.StatusForbidden, "FORBIDDEN", "acceso denegado")
	default:
		// Loguear el error interno para trazabilidad (buena práctica en producción)
		fmt.Printf("[ERROR] error interno de servidor: %v\n", err)
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "error interno del servidor")
	}
}

// ── mensajes por tag de validación ───────────────────────

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s es requerido", fe.Field())
	case "email":
		return "debe ser un email válido"
	case "rut":
		return "debe ser un RUT chileno válido (ej: 12345678-9)"
	case "min":
		return fmt.Sprintf("mínimo %s caracteres", fe.Param())
	case "max":
		return fmt.Sprintf("máximo %s caracteres", fe.Param())
	case "oneof":
		opts := strings.ReplaceAll(fe.Param(), " ", " | ")
		return fmt.Sprintf("debe ser uno de: %s", opts)
	case "hexcolor":
		return "debe ser un color hexadecimal válido (ej: #E63946)"
	case "uuid4":
		return "debe ser un UUID válido"
	case "url":
		return "debe ser una URL válida"
	default:
		return fmt.Sprintf("valor inválido para la regla '%s'", fe.Tag())
	}
}

var rutRegexp = regexp.MustCompile(`^[0-9]+-[0-9kK]$`)

// ValidateRUT verifica si un RUT chileno es válido matemáticamente.
func ValidateRUT(rut string) bool {
	clean := strings.ReplaceAll(rut, ".", "")
	clean = strings.ReplaceAll(clean, " ", "")
	clean = strings.ReplaceAll(clean, "_", "")
	clean = strings.ToLower(clean)

	if !rutRegexp.MatchString(clean) {
		return false
	}

	parts := strings.Split(clean, "-")
	numPart := parts[0]
	dvPart := parts[1]

	num, err := strconv.Atoi(numPart)
	if err != nil {
		return false
	}

	return calculateDV(num) == dvPart
}

func calculateDV(rut int) string {
	sum := 0
	multiplier := 2

	for rut > 0 {
		sum += (rut % 10) * multiplier
		rut /= 10
		multiplier++
		if multiplier > 7 {
			multiplier = 2
		}
	}

	res := 11 - (sum % 11)
	if res == 11 {
		return "0"
	}
	if res == 10 {
		return "k"
	}
	return strconv.Itoa(res)
}

// CleanRUT remueve puntos, espacios y unifica el formato a XXXXXXXX-X (con guion y dígito verificador en minúscula).
func CleanRUT(rut string) string {
	clean := strings.ReplaceAll(rut, ".", "")
	clean = strings.ReplaceAll(clean, " ", "")
	clean = strings.ReplaceAll(clean, "_", "")
	clean = strings.ReplaceAll(clean, "-", "")
	clean = strings.ToLower(clean)

	if len(clean) < 2 {
		return rut
	}

	numPart := clean[:len(clean)-1]
	dvPart := clean[len(clean)-1:]
	return numPart + "-" + dvPart
}
