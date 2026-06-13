-- 001_admin_panel_auth.sql
-- Adds admin capabilities to auth DB and creates seed admin account.

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS blocked_at TIMESTAMP NULL,
    ADD COLUMN IF NOT EXISTS block_reason TEXT NULL;

CREATE INDEX IF NOT EXISTS idx_users_is_admin ON users(is_admin);
CREATE INDEX IF NOT EXISTS idx_users_blocked_at ON users(blocked_at DESC);

CREATE TABLE IF NOT EXISTS admin_logs (
    id SERIAL PRIMARY KEY,
    admin_user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    action VARCHAR(100) NOT NULL,
    target_type VARCHAR(50),
    target_id VARCHAR(255),
    details JSONB,
    ip_address INET,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_admin_logs_admin_user_id ON admin_logs(admin_user_id);
CREATE INDEX IF NOT EXISTS idx_admin_logs_created_at ON admin_logs(created_at DESC);

CREATE TABLE IF NOT EXISTS app_settings (
    key VARCHAR(100) PRIMARY KEY,
    value TEXT NOT NULL,
    description TEXT,
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

INSERT INTO app_settings (key, value, description)
VALUES
    ('max_recording_seconds', '600', 'Maximum recording duration in seconds'),
    ('max_entries_per_user', '1000', 'Maximum diary entries per user')
ON CONFLICT (key) DO NOTHING;

DO $$
DECLARE
    generated_password TEXT;
    generated_hash TEXT;
    admin_id TEXT;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM users WHERE email = 'admin@voicediary.com') THEN
        generated_password := replace(encode(gen_random_bytes(12), 'base64'), '/', '_');
        generated_hash := crypt(generated_password, gen_salt('bf', 10));
        admin_id := gen_random_uuid()::text;

        INSERT INTO users (
            id,
            email,
            password_hash,
            username,
            is_admin,
            created_at,
            updated_at
        ) VALUES (
            admin_id,
            'admin@voicediary.com',
            generated_hash,
            'System Admin',
            TRUE,
            NOW(),
            NOW()
        );

        RAISE NOTICE 'Seed admin created: email=admin@voicediary.com password=%', generated_password;
    ELSE
        UPDATE users
        SET is_admin = TRUE,
            updated_at = NOW()
        WHERE email = 'admin@voicediary.com'
          AND is_admin = FALSE;

        RAISE NOTICE 'Admin seed exists: email=admin@voicediary.com (is_admin ensured)';
    END IF;
END $$;

COMMIT;
