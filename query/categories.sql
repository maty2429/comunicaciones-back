-- name: ListCategories :many
SELECT * FROM categories
WHERE deleted_at IS NULL
ORDER BY name;

-- name: ListCategoriesByModule :many
SELECT * FROM categories
WHERE deleted_at IS NULL AND module = $1
ORDER BY name;

-- name: GetCategory :one
SELECT * FROM categories
WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateCategory :one
INSERT INTO categories (name, color, module)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateCategory :one
UPDATE categories
SET name = $1, color = $2, module = $3, updated_at = NOW()
WHERE id = $4 AND deleted_at IS NULL
RETURNING *;
