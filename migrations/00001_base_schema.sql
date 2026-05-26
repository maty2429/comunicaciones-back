-- +goose Up

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- =========================================================
-- ROLES Y USUARIOS
-- =========================================================

CREATE TABLE roles (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(50) NOT NULL UNIQUE,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
    id                   UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    rut                  VARCHAR(12)  NOT NULL UNIQUE,
    email                VARCHAR(255) NOT NULL UNIQUE,
    password_hash        TEXT         NOT NULL,
    first_name           VARCHAR(100) NOT NULL,
    last_name            VARCHAR(100) NOT NULL,
    department           VARCHAR(150),
    job_title            VARCHAR(150),
    avatar_url           TEXT,
    is_active            BOOLEAN      NOT NULL DEFAULT TRUE,
    must_change_password BOOLEAN      NOT NULL DEFAULT FALSE,
    password_changed_at  TIMESTAMPTZ,
    deleted_at           TIMESTAMPTZ,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_rut        ON users(rut);
CREATE INDEX idx_users_email      ON users(email);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);

CREATE TABLE user_roles (
    user_id     UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id     UUID        NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE user_devices (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    push_token TEXT        NOT NULL,
    platform   VARCHAR(20) NOT NULL,
    is_active  BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_user_devices_platform CHECK (platform IN ('android','ios'))
);

CREATE INDEX idx_user_devices_user_id ON user_devices(user_id);

CREATE TABLE password_reset_tokens (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   TEXT        NOT NULL,
    expires_at   TIMESTAMPTZ NOT NULL,
    used_at      TIMESTAMPTZ,
    requested_ip INET,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_password_reset_user_id ON password_reset_tokens(user_id);
CREATE INDEX idx_password_reset_expires ON password_reset_tokens(expires_at);

-- =========================================================
-- ARCHIVOS MULTIMEDIA
-- =========================================================

CREATE TABLE media_files (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    filename      TEXT         NOT NULL UNIQUE,
    original_name TEXT         NOT NULL,
    mime_type     VARCHAR(100) NOT NULL,
    size_bytes    BIGINT       NOT NULL,
    width         INT,
    height        INT,
    module        VARCHAR(50),
    uploaded_by   UUID         REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- =========================================================
-- CATEGORÍAS
-- =========================================================

CREATE TABLE categories (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL,
    color      VARCHAR(7),
    module     VARCHAR(30)  NOT NULL DEFAULT 'news',
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_categories_module CHECK (module IN ('news','banners','bulletins','protocols','general'))
);

CREATE INDEX idx_categories_module     ON categories(module);
CREATE INDEX idx_categories_deleted_at ON categories(deleted_at);

-- =========================================================
-- NOTICIAS
-- =========================================================

CREATE TABLE news (
    id             UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    title          VARCHAR(255) NOT NULL,
    slug           VARCHAR(255) NOT NULL UNIQUE,
    excerpt        TEXT,
    category_id    UUID         REFERENCES categories(id) ON DELETE SET NULL,
    cover_media_id UUID         REFERENCES media_files(id) ON DELETE SET NULL,
    content_json   JSONB        NOT NULL DEFAULT '{}',
    body_html      TEXT,
    status         VARCHAR(20)  NOT NULL DEFAULT 'draft',
    likes_count    INT          NOT NULL DEFAULT 0,
    views_count    INT          NOT NULL DEFAULT 0,
    published_at   TIMESTAMPTZ,
    scheduled_at   TIMESTAMPTZ,
    created_by     UUID         REFERENCES users(id) ON DELETE SET NULL,
    deleted_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_news_status CHECK (status IN ('draft','scheduled','published','archived'))
);

CREATE INDEX idx_news_status       ON news(status);
CREATE INDEX idx_news_published_at ON news(published_at DESC);
CREATE INDEX idx_news_deleted_at   ON news(deleted_at);

CREATE TABLE news_revisions (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    news_id      UUID         NOT NULL REFERENCES news(id) ON DELETE CASCADE,
    title        VARCHAR(255) NOT NULL,
    content_json JSONB        NOT NULL,
    body_html    TEXT,
    edited_by    UUID         REFERENCES users(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_news_revisions_news_id ON news_revisions(news_id);

CREATE TABLE news_likes (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    news_id    UUID        NOT NULL REFERENCES news(id) ON DELETE CASCADE,
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (news_id, user_id)
);

CREATE INDEX idx_news_likes_news_id ON news_likes(news_id);
CREATE INDEX idx_news_likes_user_id ON news_likes(user_id);

CREATE TABLE saved_news (
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    news_id    UUID        NOT NULL REFERENCES news(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, news_id)
);

CREATE INDEX idx_saved_news_user_id ON saved_news(user_id);

-- =========================================================
-- BANNERS
-- =========================================================

CREATE TABLE banners (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    title        VARCHAR(255) NOT NULL,
    image_id     UUID         REFERENCES media_files(id) ON DELETE SET NULL,
    action_type  VARCHAR(30)  NOT NULL DEFAULT 'none',
    action_value TEXT,
    is_active    BOOLEAN      NOT NULL DEFAULT TRUE,
    order_index  INT          NOT NULL DEFAULT 0,
    deleted_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_banners_action_type
        CHECK (action_type IN ('none','news','bulletin','protocol','external_url'))
);

-- =========================================================
-- BOLETINES
-- =========================================================

CREATE TABLE bulletins (
    id             UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    title          VARCHAR(255) NOT NULL,
    description    TEXT,
    cover_media_id UUID         REFERENCES media_files(id) ON DELETE SET NULL,
    file_media_id  UUID         REFERENCES media_files(id) ON DELETE SET NULL,
    published_at   TIMESTAMPTZ,
    deleted_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- =========================================================
-- DIRECTORIO DE CONTACTOS
-- =========================================================

CREATE TABLE contacts (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    unit_name  VARCHAR(255) NOT NULL,
    department VARCHAR(150),
    phones     JSONB        NOT NULL DEFAULT '[]',
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_contacts_deleted_at ON contacts(deleted_at);

-- =========================================================
-- PROTOCOLOS DE EMERGENCIA
-- =========================================================

CREATE TABLE protocols (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    code            VARCHAR(50)  UNIQUE,
    title           VARCHAR(150) NOT NULL,
    description     TEXT,
    emergency_phone VARCHAR(50),
    content_json    JSONB        NOT NULL DEFAULT '{}',
    deleted_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_protocols_deleted_at ON protocols(deleted_at);

-- =========================================================
-- NOTIFICACIONES
-- =========================================================

CREATE TABLE notifications (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    title         VARCHAR(255) NOT NULL,
    body          TEXT         NOT NULL,
    target_type   VARCHAR(30)  NOT NULL DEFAULT 'specific_users',
    target_filter JSONB,
    linked_type   VARCHAR(30),
    linked_id     UUID,
    created_by    UUID         REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_notifications_target_type
        CHECK (target_type IN ('all','department','role','specific_users')),
    CONSTRAINT chk_notifications_linked_type
        CHECK (linked_type IN ('news','bulletin','protocol') OR linked_type IS NULL)
);

CREATE TABLE notification_recipients (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id UUID        NOT NULL REFERENCES notifications(id) ON DELETE CASCADE,
    user_id         UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    read_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (notification_id, user_id)
);

CREATE INDEX idx_notif_recipients_notification_id ON notification_recipients(notification_id);
CREATE INDEX idx_notif_recipients_unread
    ON notification_recipients(user_id)
    WHERE read_at IS NULL;

-- +goose Down

DROP TABLE IF EXISTS notification_recipients;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS protocols;
DROP TABLE IF EXISTS contacts;
DROP TABLE IF EXISTS bulletins;
DROP TABLE IF EXISTS banners;
DROP TABLE IF EXISTS saved_news;
DROP TABLE IF EXISTS news_likes;
DROP TABLE IF EXISTS news_revisions;
DROP TABLE IF EXISTS news;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS media_files;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS user_devices;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS roles;
DROP EXTENSION IF EXISTS "pgcrypto";
