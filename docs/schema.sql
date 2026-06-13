-- Voice Diary (e_Diary) — PostgreSQL DDL
-- Источник: backend/*/migrations/001_*.go
-- auth_db и diary_db — разные инстансы; FK между ними в проде нет (логическая связь по user_id).
--
-- СВЯЗИ (логические, без FK в БД):
--   users 1 ──< diary_entries        (diary_entries.user_id → users.id)
--   users 1 ──< search_index_meta    (search_index_meta.user_id → users.id)
--   diary_entries 1 ── 0..1 search_index_meta  (search_index_meta.entry_id → diary_entries.id)
--
-- Для ER с линиями FK: см. schema-with-fk.sql или schema.dbml (Ref: ...)

-- =============================================================================
-- auth_db (auth-service, postgres-auth:5432)
-- =============================================================================

CREATE TABLE users (
    id              VARCHAR(255) PRIMARY KEY,
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    username        VARCHAR(255) NOT NULL,
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users (email);

COMMENT ON TABLE users IS 'Пользователи; id = UUID из auth-service';
COMMENT ON COLUMN users.password_hash IS 'bcrypt';
-- Сессии JWT хранятся в Redis, не в PostgreSQL

-- =============================================================================
-- diary_db (diary-service, postgres-diary:5432)
-- =============================================================================

CREATE TABLE diary_entries (
    id                  VARCHAR(255) PRIMARY KEY,
    user_id             VARCHAR(255) NOT NULL,  -- → users.id (auth_db, логически)
    title               VARCHAR(500) NOT NULL,
    audio_file_id       VARCHAR(255) NOT NULL,  -- → MinIO {user_id}/{audio_file_id}
    duration_seconds    INTEGER NOT NULL,
    transcription       TEXT,
    segments            JSONB,                  -- [{StartTimeMs, EndTimeMs, Text}, ...]
    language            VARCHAR(50),
    sentiment           VARCHAR(50),
    emotions            TEXT[],
    keywords            TEXT[],
    tags                TEXT[],
    summary             TEXT,
    status              INTEGER NOT NULL DEFAULT 0,
    created_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_entries_user_id ON diary_entries (user_id);
CREATE INDEX idx_entries_created_at ON diary_entries (created_at);
CREATE INDEX idx_entries_status ON diary_entries (status);

COMMENT ON TABLE diary_entries IS 'Голосовые записи дневника';
COMMENT ON COLUMN diary_entries.status IS '0=uploaded, 1=transcribing, 2=transcribed, 3=analyzing, 4=completed, 5=failed';

-- Логическая связь (для ER-инструментов; выполнять только если БД объединены):
-- ALTER TABLE diary_entries
--     ADD CONSTRAINT fk_diary_entries_user
--     FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE;

-- =============================================================================
-- search_db (search-service, postgres-search:5434)
-- Плановая схема (projstaff / архитектура). В Go-коде миграций пока нет.
-- Назначение: метаданные индексации в Elasticsearch (документ в ES — источник для поиска).
-- =============================================================================

CREATE TABLE search_index_meta (
    entry_id        VARCHAR(255) PRIMARY KEY,   -- = diary_entries.id = _id в ES
    user_id         VARCHAR(255) NOT NULL,      -- → users.id (логически)
    indexed_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version         INTEGER NOT NULL DEFAULT 1  -- инкремент при ReindexEntry / UpdateEntry
);

CREATE INDEX idx_search_index_meta_user_id ON search_index_meta (user_id);
CREATE INDEX idx_search_index_meta_indexed_at ON search_index_meta (indexed_at DESC);

COMMENT ON TABLE search_index_meta IS 'Учёт проиндексированных записей в Elasticsearch (индекс diary_entries)';
COMMENT ON COLUMN search_index_meta.version IS 'Версия документа в ES; растёт при переиндексации';

-- Логические связи (разные инстансы PostgreSQL):
-- ALTER TABLE search_index_meta
--     ADD CONSTRAINT fk_search_index_meta_entry
--     FOREIGN KEY (entry_id) REFERENCES diary_entries (id) ON DELETE CASCADE;
