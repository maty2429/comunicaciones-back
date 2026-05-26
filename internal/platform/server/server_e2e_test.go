package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"comunicaciones/internal/platform/database"
	"comunicaciones/internal/platform/server"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type e2eServer struct {
	ts *httptest.Server
}

type userResponse struct {
	ID         string  `json:"id"`
	RUT        string  `json:"rut"`
	Email      string  `json:"email"`
	FirstName  string  `json:"first_name"`
	LastName   string  `json:"last_name"`
	Department *string `json:"department"`
	JobTitle   *string `json:"job_title"`
	IsActive   bool    `json:"is_active"`
}

type categoryResponse struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Color  *string `json:"color"`
	Module string  `json:"module"`
}

func TestUserRegistration_E2E(t *testing.T) {
	env := newE2EServer(t)

	testEmail := "e2e_test_" + uuid.New().String()[:8] + "@example.com"
	createdUser := createUser(t, env, map[string]any{
		"rut":        testRUT(),
		"email":      testEmail,
		"password":   "password_seguro_e2e",
		"first_name": "Usuario",
		"last_name":  "De Pruebas E2E",
	})

	assert.NotEmpty(t, createdUser.ID)
	assert.Equal(t, testEmail, createdUser.Email)

	resp := doJSON(t, http.MethodGet, env.url("/api/v1/users/"+createdUser.ID), nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var fetchedUser userResponse
	decodeJSON(t, resp, &fetchedUser)
	assert.Equal(t, createdUser.ID, fetchedUser.ID)
	assert.Equal(t, testEmail, fetchedUser.Email)
}

func TestUserPatch_E2E(t *testing.T) {
	env := newE2EServer(t)

	department := "Urgencias"
	jobTitle := "Técnico"
	createdUser := createUser(t, env, map[string]any{
		"rut":        testRUT(),
		"email":      "e2e_patch_" + uuid.New().String()[:8] + "@example.com",
		"password":   "password_seguro_e2e",
		"first_name": "Usuario",
		"last_name":  "Parcial",
		"department": department,
		"job_title":  jobTitle,
	})

	patchResp := doJSON(t, http.MethodPatch, env.url("/api/v1/users/"+createdUser.ID), map[string]any{
		"first_name": "Usuario Editado",
	})
	defer patchResp.Body.Close()
	assert.Equal(t, http.StatusOK, patchResp.StatusCode)

	var patchedName userResponse
	decodeJSON(t, patchResp, &patchedName)
	assert.Equal(t, "Usuario Editado", patchedName.FirstName)
	assert.Equal(t, "Parcial", patchedName.LastName)
	require.NotNil(t, patchedName.Department)
	assert.Equal(t, department, *patchedName.Department)
	assert.True(t, patchedName.IsActive)

	patchResp = doJSON(t, http.MethodPatch, env.url("/api/v1/users/"+createdUser.ID), map[string]any{
		"is_active": false,
	})
	defer patchResp.Body.Close()
	assert.Equal(t, http.StatusOK, patchResp.StatusCode)

	var patchedActive userResponse
	decodeJSON(t, patchResp, &patchedActive)
	assert.False(t, patchedActive.IsActive)

	patchResp = doJSON(t, http.MethodPatch, env.url("/api/v1/users/"+createdUser.ID), map[string]any{
		"department": nil,
	})
	defer patchResp.Body.Close()
	assert.Equal(t, http.StatusOK, patchResp.StatusCode)

	var patchedDepartment userResponse
	decodeJSON(t, patchResp, &patchedDepartment)
	assert.Nil(t, patchedDepartment.Department)

	getResp := doJSON(t, http.MethodGet, env.url("/api/v1/users/"+createdUser.ID), nil)
	defer getResp.Body.Close()
	assert.Equal(t, http.StatusOK, getResp.StatusCode)

	var fetchedUser userResponse
	decodeJSON(t, getResp, &fetchedUser)
	assert.Equal(t, "Usuario Editado", fetchedUser.FirstName)
	assert.False(t, fetchedUser.IsActive)
	assert.Nil(t, fetchedUser.Department)
	require.NotNil(t, fetchedUser.JobTitle)
	assert.Equal(t, jobTitle, *fetchedUser.JobTitle)
}

func TestCategoryLifecycle_E2E(t *testing.T) {
	env := newE2EServer(t)

	color := "#E63946"
	categoryName := "E2E Categoría " + uuid.New().String()[:8]
	createdCategory := createCategory(t, env, map[string]any{
		"name":   categoryName,
		"color":  color,
		"module": "news",
	})

	assert.NotEmpty(t, createdCategory.ID)
	assert.Equal(t, categoryName, createdCategory.Name)
	assert.Equal(t, "news", createdCategory.Module)

	getResp := doJSON(t, http.MethodGet, env.url("/api/v1/categories/"+createdCategory.ID), nil)
	defer getResp.Body.Close()
	assert.Equal(t, http.StatusOK, getResp.StatusCode)

	var fetchedCategory categoryResponse
	decodeJSON(t, getResp, &fetchedCategory)
	assert.Equal(t, createdCategory.ID, fetchedCategory.ID)
	assert.Equal(t, categoryName, fetchedCategory.Name)

	patchResp := doJSON(t, http.MethodPatch, env.url("/api/v1/categories/"+createdCategory.ID), map[string]any{
		"name":   categoryName + " Editada",
		"module": "general",
	})
	defer patchResp.Body.Close()
	assert.Equal(t, http.StatusOK, patchResp.StatusCode)

	var patchedCategory categoryResponse
	decodeJSON(t, patchResp, &patchedCategory)
	assert.Equal(t, categoryName+" Editada", patchedCategory.Name)
	assert.Equal(t, "general", patchedCategory.Module)
	require.NotNil(t, patchedCategory.Color)
	assert.Equal(t, color, *patchedCategory.Color)

	patchResp = doJSON(t, http.MethodPatch, env.url("/api/v1/categories/"+createdCategory.ID), map[string]any{
		"color": nil,
	})
	defer patchResp.Body.Close()
	assert.Equal(t, http.StatusOK, patchResp.StatusCode)

	var clearedColor categoryResponse
	decodeJSON(t, patchResp, &clearedColor)
	assert.Nil(t, clearedColor.Color)

	listResp := doJSON(t, http.MethodGet, env.url("/api/v1/categories?module=general"), nil)
	defer listResp.Body.Close()
	assert.Equal(t, http.StatusOK, listResp.StatusCode)

	var categories []categoryResponse
	decodeJSON(t, listResp, &categories)
	assert.Contains(t, categoryIDs(categories), createdCategory.ID)
}

func newE2EServer(t *testing.T) *e2eServer {
	t.Helper()

	dbURL := loadTestEnv()
	if dbURL == "" {
		t.Skip("DATABASE_URL no está configurada, omitiendo prueba E2E")
	}

	pool := database.MustConnect(dbURL)
	srv := server.New(pool)
	ts := httptest.NewServer(srv)

	t.Cleanup(func() {
		ts.Close()
		pool.Close()
	})

	return &e2eServer{ts: ts}
}

func (e *e2eServer) url(path string) string {
	return e.ts.URL + path
}

func createUser(t *testing.T, env *e2eServer, body map[string]any) userResponse {
	t.Helper()

	resp := doJSON(t, http.MethodPost, env.url("/api/v1/users"), body)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var createdUser userResponse
	decodeJSON(t, resp, &createdUser)
	require.NotEmpty(t, createdUser.ID)

	return createdUser
}

func createCategory(t *testing.T, env *e2eServer, body map[string]any) categoryResponse {
	t.Helper()

	resp := doJSON(t, http.MethodPost, env.url("/api/v1/categories"), body)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var createdCategory categoryResponse
	decodeJSON(t, resp, &createdCategory)
	require.NotEmpty(t, createdCategory.ID)

	return createdCategory
}

func doJSON(t *testing.T, method, url string, body any) *http.Response {
	t.Helper()

	var reqBody *bytes.Buffer
	if body != nil {
		reqJSON, err := json.Marshal(body)
		require.NoError(t, err)
		reqBody = bytes.NewBuffer(reqJSON)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req, err := http.NewRequest(method, url, reqBody)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func decodeJSON(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	require.NoError(t, json.NewDecoder(resp.Body).Decode(dst))
}

func categoryIDs(categories []categoryResponse) []string {
	ids := make([]string, len(categories))
	for i, category := range categories {
		ids[i] = category.ID
	}
	return ids
}

func testRUT() string {
	id := uuid.New()
	num := 19000000 + int(id[0])*1000 + int(id[1])
	return fmt.Sprintf("%d-%s", num, calculateDV(num))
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
	return fmt.Sprintf("%d", res)
}

func loadTestEnv() string {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL != "" {
		return dbURL
	}
	dir, err := os.Getwd()
	if err == nil {
		for {
			envPath := filepath.Join(dir, ".env")
			if _, err := os.Stat(envPath); err == nil {
				content, err := os.ReadFile(envPath)
				if err == nil {
					lines := strings.Split(string(content), "\n")
					for _, line := range lines {
						if strings.HasPrefix(line, "DATABASE_URL=") {
							dbURL = strings.TrimPrefix(line, "DATABASE_URL=")
							dbURL = strings.TrimSpace(dbURL)
							os.Setenv("DATABASE_URL", dbURL)
							return dbURL
						}
					}
				}
				break
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return dbURL
}
