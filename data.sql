-- =========================================================
-- HCSBApp - Correcciones Críticas sobre Esquema Base
-- Aplicar DESPUÉS del esquema base ya existente
-- Idempotente: se puede ejecutar varias veces sin romper nada
-- =========================================================

BEGIN;

-- =========================================================
-- 1. MIGRAR TIMESTAMP -> TIMESTAMPTZ
-- ---------------------------------------------------------
-- TIMESTAMP sin zona horaria es un bug latente. Si el server
-- está en UTC y el panel web envía hora local de Chile, las
-- fechas se guardan mal. TIMESTAMPTZ siempre guarda en UTC
-- y convierte según la zona del cliente.
-- =========================================================

DO $$
DECLARE
r RECORD;
BEGIN
FOR r IN
SELECT table_name, column_name
FROM information_schema.columns
WHERE table_schema = 'public'
  AND data_type = 'timestamp without time zone'
  AND table_name IN (
                     'users','media_files','roles','user_roles','user_devices',
                     'categories','news','news_revisions','news_likes','saved_news',
                     'banners','bulletins','contacts','protocols',
                     'notifications','notification_recipients'
    )
    LOOP
        EXECUTE format(
          'ALTER TABLE %I ALTER COLUMN %I TYPE TIMESTAMPTZ USING %I AT TIME ZONE ''America/Santiago''',
          r.table_name, r.column_name, r.column_name
        );
END LOOP;
END $$;

-- =========================================================
-- 2. TRIGGERS PARA CONTADORES DE NOTICIAS
-- ---------------------------------------------------------
-- Mantiene likes_count sincronizado automáticamente.
-- Evita bugs cuando alguien olvida actualizar el contador
-- desde el código Go.
-- =========================================================

CREATE OR REPLACE FUNCTION fn_news_likes_counter()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
UPDATE news SET likes_count = likes_count + 1 WHERE id = NEW.news_id;
RETURN NEW;
ELSIF TG_OP = 'DELETE' THEN
UPDATE news SET likes_count = GREATEST(likes_count - 1, 0) WHERE id = OLD.news_id;
RETURN OLD;
END IF;
RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_news_likes_counter ON news_likes;
CREATE TRIGGER trg_news_likes_counter
    AFTER INSERT OR DELETE ON news_likes
FOR EACH ROW EXECUTE FUNCTION fn_news_likes_counter();

-- =========================================================
-- 3. TABLA DE VISTAS DE NOTICIAS
-- ---------------------------------------------------------
-- Permite contar vistas únicas por usuario y tener
-- métricas reales (no solo un contador inflado).
-- =========================================================

CREATE TABLE IF NOT EXISTS news_views (
                                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    news_id UUID NOT NULL REFERENCES news(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,

    -- Útil para vistas anónimas o agrupar por sesión
    session_id VARCHAR(100),
    platform VARCHAR(20),

    viewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_news_views_platform
    CHECK (platform IN ('android','ios','web') OR platform IS NULL)
    );

CREATE INDEX IF NOT EXISTS idx_news_views_news_id ON news_views(news_id);
CREATE INDEX IF NOT EXISTS idx_news_views_user_id ON news_views(user_id);
CREATE INDEX IF NOT EXISTS idx_news_views_viewed_at ON news_views(viewed_at DESC);

-- Trigger para mantener views_count sincronizado
CREATE OR REPLACE FUNCTION fn_news_views_counter()
RETURNS TRIGGER AS $$
BEGIN
UPDATE news SET views_count = views_count + 1 WHERE id = NEW.news_id;
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_news_views_counter ON news_views;
CREATE TRIGGER trg_news_views_counter
    AFTER INSERT ON news_views
    FOR EACH ROW EXECUTE FUNCTION fn_news_views_counter();

-- =========================================================
-- 4. AUDITORÍA GLOBAL
-- ---------------------------------------------------------
-- Tabla central para trazabilidad de acciones críticas:
-- quién creó/editó/borró qué, cuándo, desde dónde.
-- =========================================================

CREATE TABLE IF NOT EXISTS audit_log (
                                         id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID REFERENCES users(id) ON DELETE SET NULL,

    action VARCHAR(50) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id UUID,

    old_values JSONB,
    new_values JSONB,

    ip_address INET,
    user_agent TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_audit_log_action
    CHECK (action IN (
           'create','update','delete','restore',
           'publish','unpublish','archive',
           'login','logout','login_failed',
           'password_change','password_reset',
           'notification_sent'
                     ))
    );

CREATE INDEX IF NOT EXISTS idx_audit_log_user_id ON audit_log(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_entity ON audit_log(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_created_at ON audit_log(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_log_action ON audit_log(action);

-- =========================================================
-- 5. REVISIONES PARA PROTOCOLOS DE EMERGENCIA
-- ---------------------------------------------------------
-- Los protocolos son contenido crítico (médico/emergencias).
-- Si alguien los edita mal, hay que poder volver atrás.
-- =========================================================

CREATE TABLE IF NOT EXISTS protocols_revisions (
                                                   id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    protocol_id UUID NOT NULL REFERENCES protocols(id) ON DELETE CASCADE,

    title VARCHAR(150) NOT NULL,
    description TEXT,
    emergency_phone VARCHAR(50),
    content_json JSONB NOT NULL,

    edited_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_protocols_revisions_protocol_id
    ON protocols_revisions(protocol_id);

-- =========================================================
-- 6. SEGMENTACIÓN DE NOTIFICACIONES
-- ---------------------------------------------------------
-- Permite enviar notificaciones a:
-- - Todos los usuarios activos
-- - Un departamento
-- - Un rol específico
-- - Una lista manual
-- Sin tener que crear notification_recipients uno por uno
-- desde el cliente.
-- =========================================================

ALTER TABLE notifications
    ADD COLUMN IF NOT EXISTS target_type VARCHAR(30) NOT NULL DEFAULT 'specific_users',
    ADD COLUMN IF NOT EXISTS target_filter JSONB;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.check_constraints
        WHERE constraint_name = 'chk_notifications_target_type'
    ) THEN
ALTER TABLE notifications
    ADD CONSTRAINT chk_notifications_target_type
        CHECK (target_type IN ('all','department','role','specific_users'));
END IF;
END $$;

-- Ejemplos de target_filter según target_type:
--   target_type = 'department'      -> {"department": "Urgencias"}
--   target_type = 'role'            -> {"role_name": "editor"}
--   target_type = 'specific_users'  -> {"user_ids": ["uuid1","uuid2"]}
--   target_type = 'all'             -> NULL

-- =========================================================
-- 7. RESET DE CONTRASEÑAS
-- ---------------------------------------------------------
-- Necesario para "olvidé mi contraseña" y para que admin
-- pueda forzar cambio de credenciales.
-- =========================================================

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS must_change_password BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS password_changed_at TIMESTAMPTZ;

CREATE TABLE IF NOT EXISTS password_reset_tokens (
                                                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL,

    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,

    requested_ip INET,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_password_reset_user_id
    ON password_reset_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_password_reset_expires
    ON password_reset_tokens(expires_at);

-- =========================================================
-- 8. UNIQUE EN PUSH TOKENS
-- ---------------------------------------------------------
-- Evita tokens duplicados cuando un usuario reinstala
-- la app o cambia de dispositivo.
-- =========================================================

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_indexes
        WHERE indexname = 'uq_user_devices_token'
    ) THEN
CREATE UNIQUE INDEX uq_user_devices_token
    ON user_devices(push_token)
    WHERE is_active = TRUE;
END IF;
END $$;

-- =========================================================
-- 9. CHECK EN CATEGORIES.MODULE
-- ---------------------------------------------------------
-- Evita typos como 'new' en vez de 'news' que romperían
-- la categorización silenciosamente.
-- =========================================================

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.check_constraints
        WHERE constraint_name = 'chk_categories_module'
    ) THEN
ALTER TABLE categories
    ADD CONSTRAINT chk_categories_module
        CHECK (module IN ('news','banners','bulletins','protocols','general'));
END IF;
END $$;

-- =========================================================
-- 10. SOFT DELETE CONSISTENTE
-- ---------------------------------------------------------
-- Agrega deleted_at a tablas importantes que no lo tenían.
-- contacts y protocols son contenido administrable que
-- podría restaurarse después de un borrado accidental.
-- =========================================================

ALTER TABLE contacts
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

ALTER TABLE protocols
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

ALTER TABLE categories
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_contacts_deleted_at ON contacts(deleted_at);
CREATE INDEX IF NOT EXISTS idx_protocols_deleted_at ON protocols(deleted_at);
CREATE INDEX IF NOT EXISTS idx_categories_deleted_at ON categories(deleted_at);

-- =========================================================
-- 11. ÍNDICE EN notification_recipients.notification_id
-- ---------------------------------------------------------
-- Para que "obtener destinatarios de la notificación X"
-- use índice y no haga full scan.
-- =========================================================

CREATE INDEX IF NOT EXISTS idx_notif_recipients_notification_id
    ON notification_recipients(notification_id);

-- =========================================================
-- 12. TRIGGER updated_at AUTOMÁTICO
-- ---------------------------------------------------------
-- Mantiene updated_at sin depender de que el código Go
-- recuerde actualizarlo en cada UPDATE.
-- =========================================================

CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE
t TEXT;
    tables_with_updated TEXT[] := ARRAY[
        'users','categories','news','banners','bulletins',
        'contacts','protocols','user_devices'
    ];
BEGIN
    FOREACH t IN ARRAY tables_with_updated LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS trg_%I_updated_at ON %I', t, t);
EXECUTE format(
        'CREATE TRIGGER trg_%I_updated_at BEFORE UPDATE ON %I
         FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at()',
        t, t
        );
END LOOP;
END $$;

-- =========================================================
-- 13. ÍNDICE PARCIAL PARA NOTIFICACIONES NO LEÍDAS
-- ---------------------------------------------------------
-- El endpoint "cuántas notis no leídas tengo" se va a
-- llamar mucho. Un índice parcial es más liviano y rápido.
-- =========================================================

CREATE INDEX IF NOT EXISTS idx_notif_recipients_unread
    ON notification_recipients(user_id)
    WHERE read_at IS NULL;

-- =========================================================
-- 14. COMENTARIOS EN TABLAS (documentación viva)
-- ---------------------------------------------------------
-- COMMENT ON queda en la BD y se puede consultar después.
-- Vale la pena para entidades importantes.
-- =========================================================

COMMENT ON COLUMN news.content_json IS
    'Fuente oficial de la noticia (estructura Tiptap por bloques). Renderizado nativo en apps.';

COMMENT ON COLUMN news.body_html IS
    'Versión derivada de content_json. Solo para previsualización web o fallback.';

COMMENT ON COLUMN banners.action_value IS
    'Valor de la acción según action_type: UUID para news/bulletin/protocol, URL completa para external_url, NULL para none.';

COMMENT ON COLUMN notifications.target_filter IS
    'JSON con criterio de segmentación. Ejemplos: {"department":"Urgencias"}, {"role_name":"editor"}, {"user_ids":["uuid1","uuid2"]}.';

COMMIT;

-- =========================================================
-- FIN DEL SCRIPT
-- ---------------------------------------------------------
-- Resumen de lo aplicado:
--  1. TIMESTAMP -> TIMESTAMPTZ en todas las tablas
--  2. Triggers automáticos para likes_count
--  3. Tabla news_views + trigger para views_count
--  4. Tabla audit_log para trazabilidad
--  5. Tabla protocols_revisions
--  6. Segmentación de notificaciones (target_type, target_filter)
--  7. Reset de contraseñas (must_change_password, password_reset_tokens)
--  8. UNIQUE en push tokens activos
--  9. CHECK en categories.module
-- 10. Soft delete en contacts, protocols, categories
-- 11. Índice faltante en notification_recipients
-- 12. Trigger updated_at automático en tablas relevantes
-- 13. Índice parcial para notificaciones no leídas
-- 14. Comentarios de documentación en columnas clave
-- =========================================================