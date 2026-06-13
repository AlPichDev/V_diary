-- Единая схема С FOREIGN KEY — только для ER-диаграмм (dbdiagram, DBeaver, нейросети).
-- В проде три инстанса: auth_db, diary_db, search_db — FK между ними не создаются.
-- Промпт: «Построй ER-диаграмму по этому SQL»

CREATE TABLE users (
    id              VARCHAR(255) PRIMARY KEY,
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    username        VARCHAR(255) NOT NULL,
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE diary_entries (
    id                  VARCHAR(255) PRIMARY KEY,
    user_id             VARCHAR(255) NOT NULL,
    title               VARCHAR(500) NOT NULL,
    audio_file_id       VARCHAR(255) NOT NULL,
    duration_seconds    INTEGER NOT NULL,
    transcription       TEXT,
    segments            JSONB,
    language            VARCHAR(50),
    sentiment           VARCHAR(50),
    emotions            TEXT[],
    keywords            TEXT[],
    tags                TEXT[],
    summary             TEXT,
    status              INTEGER NOT NULL DEFAULT 0,
    created_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_diary_entries_user
        FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE TABLE search_index_meta (
    entry_id        VARCHAR(255) PRIMARY KEY,
    user_id         VARCHAR(255) NOT NULL,
    indexed_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version         INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT fk_search_index_meta_entry
        FOREIGN KEY (entry_id) REFERENCES diary_entries (id) ON DELETE CASCADE,
    CONSTRAINT fk_search_index_meta_user
        FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX idx_users_email ON users (email);
CREATE INDEX idx_entries_user_id ON diary_entries (user_id);
CREATE INDEX idx_entries_created_at ON diary_entries (created_at);
CREATE INDEX idx_entries_status ON diary_entries (status);
CREATE INDEX idx_search_index_meta_user_id ON search_index_meta (user_id);
CREATE INDEX idx_search_index_meta_indexed_at ON search_index_meta (indexed_at DESC);
