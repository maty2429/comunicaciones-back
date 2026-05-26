-- name: GetUser :one
SELECT * FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetUserByRUT :one
SELECT * FROM users
WHERE rut = $1 AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1 AND deleted_at IS NULL;

-- name: ListUsers :many
SELECT * FROM users
WHERE deleted_at IS NULL
ORDER BY last_name, first_name;

-- name: CreateUser :one
INSERT INTO users (rut, email, password_hash, first_name, last_name, department, job_title)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateUser :one
UPDATE users
SET first_name  = $1,
    last_name   = $2,
    department  = $3,
    job_title   = $4,
    is_active   = $5,
    updated_at  = NOW()
WHERE id = $6 AND deleted_at IS NULL
RETURNING *;
