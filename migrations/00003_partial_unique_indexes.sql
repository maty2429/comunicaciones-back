-- +goose Up
-- +goose StatementBegin
BEGIN;

-- 1. Eliminar las restricciones UNIQUE globales rígidas en la tabla users
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_rut_key;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_key;

-- 2. Crear índices únicos condicionales (que excluyen registros soft-deleted)
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_rut_active ON users(rut) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email_active ON users(email) WHERE deleted_at IS NULL;

COMMIT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
BEGIN;

DROP INDEX IF EXISTS uq_users_rut_active;
DROP INDEX IF EXISTS uq_users_email_active;

ALTER TABLE users ADD CONSTRAINT users_rut_key UNIQUE (rut);
ALTER TABLE users ADD CONSTRAINT users_email_key UNIQUE (email);

COMMIT;
-- +goose StatementEnd
