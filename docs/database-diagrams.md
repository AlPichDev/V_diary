# Диаграммы баз данных — Voice Diary (e_Diary)

Документ отражает схемы по коду (`auth_db`, `diary_db`) и **плановую** `search_db` (архитектура / `projstaff.txt`; в Go пока без миграций).

Файлы для копирования: [`schema.sql`](schema.sql) · [`schema-with-fk.sql`](schema-with-fk.sql) (ER с линиями) · [`schema.dbml`](schema.dbml)

---

## ER-диаграмма (PostgreSQL)

```mermaid
erDiagram
    users ||--o{ diary_entries : "user_id"
    users ||--o{ search_index_meta : "user_id"
    diary_entries ||--o| search_index_meta : "entry_id"

    users {
        varchar_255 id PK
        varchar_255 email UK
        varchar_255 password_hash
        varchar_255 username
        timestamp created_at
        timestamp updated_at
    }

    diary_entries {
        varchar_255 id PK
        varchar_255 user_id FK
        varchar_500 title
        varchar_255 audio_file_id
        int duration_seconds
        text transcription
        jsonb segments
        varchar_50 language
        varchar_50 sentiment
        text_array emotions
        text_array keywords
        text_array tags
        text summary
        int status
        timestamp created_at
        timestamp updated_at
    }

    search_index_meta {
        varchar_255 entry_id PK
        varchar_255 user_id FK
        timestamp indexed_at
        int version
    }
```

> `search_index_meta` — **search_db**, плановая таблица. Связи логические (три инстанса PostgreSQL). Полнотекстовый поиск — в **Elasticsearch** (индекс `diary_entries`).

---

## SQL — вставить в нейросеть / dbdiagram / DBeaver

Скопируйте блок целиком. Промпт: *«Построй ER-диаграмму по этому SQL»*.

```sql
-- auth_db
CREATE TABLE users (
    id              VARCHAR(255) PRIMARY KEY,
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    username        VARCHAR(255) NOT NULL,
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_users_email ON users (email);

-- diary_db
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
    updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_entries_user_id ON diary_entries (user_id);
CREATE INDEX idx_entries_created_at ON diary_entries (created_at);
CREATE INDEX idx_entries_status ON diary_entries (status);

-- search_db (план; search-service + Elasticsearch)
CREATE TABLE search_index_meta (
    entry_id        VARCHAR(255) PRIMARY KEY,
    user_id         VARCHAR(255) NOT NULL,
    indexed_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version         INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_search_index_meta_user_id ON search_index_meta (user_id);
CREATE INDEX idx_search_index_meta_indexed_at ON search_index_meta (indexed_at DESC);

-- логические связи (разные инстансы PostgreSQL):
-- ALTER TABLE diary_entries ADD FOREIGN KEY (user_id) REFERENCES users (id);
-- ALTER TABLE search_index_meta ADD FOREIGN KEY (entry_id) REFERENCES diary_entries (id);
```

---

## DBML — для [dbdiagram.io](https://dbdiagram.io)

Промпт: *«Визуализируй схему»* или вставьте на сайт → Export PNG/SVG.

```dbml
Table users {
  id varchar(255) [pk]
  email varchar(255) [unique, not null]
  password_hash varchar(255) [not null]
  username varchar(255) [not null]
  created_at timestamp [not null]
  updated_at timestamp [not null]
}

Table diary_entries {
  id varchar(255) [pk]
  user_id varchar(255) [not null]
  title varchar(500) [not null]
  audio_file_id varchar(255) [not null]
  duration_seconds int [not null]
  transcription text
  segments jsonb
  language varchar(50)
  sentiment varchar(50)
  emotions text[]
  keywords text[]
  tags text[]
  summary text
  status int [not null, default: 0]
  created_at timestamp [not null]
  updated_at timestamp [not null]
}

Table search_index_meta {
  entry_id varchar(255) [pk, note: 'search_db, план']
  user_id varchar(255) [not null]
  indexed_at timestamp [not null]
  version int [not null, default: 1]
}

Ref: diary_entries.user_id > users.id
Ref: search_index_meta.entry_id - diary_entries.id
Ref: search_index_meta.user_id > users.id
```

---

## PostgreSQL — `search_db` (план)

**Контейнер:** `postgres-search` · **Порт:** 5434 · **Сервис:** search-service  

Метаданные индексации в **Elasticsearch** (после `IndexEntry` / consumer `search_index_queue` по архитектуре).

| Поле | Тип | Описание |
|------|-----|----------|
| `entry_id` | PK | = `diary_entries.id` = `_id` документа в ES |
| `user_id` | NOT NULL | Владелец записи |
| `indexed_at` | TIMESTAMP | Когда последний раз попало в ES |
| `version` | INT | Версия при переиндексации (`ReindexEntry`) |

```mermaid
erDiagram
    diary_entries ||--o| search_index_meta : "entry_id"
    search_index_meta }o--|| elasticsearch_doc : "зеркало метаданных"

    search_index_meta {
        varchar entry_id PK
        varchar user_id
        timestamp indexed_at
        int version
    }

    elasticsearch_doc {
        keyword entry_id
        keyword user_id
        text title
        text transcription
    }
```

---

## Обзор хранилищ

```mermaid
flowchart TB
    subgraph PostgreSQL["PostgreSQL (3 инстанса)"]
        auth_db[(auth_db<br/>auth-service)]
        diary_db[(diary_db<br/>diary-service)]
        search_pg[(search_db<br/>search_index_meta)]
    end

    subgraph Other["Другие хранилища"]
        redis[(Redis<br/>сессии JWT)]
        es[(Elasticsearch<br/>индекс diary_entries)]
        minio[(MinIO<br/>bucket voice-diary-audio)]
    end

    auth_svc[auth-service] --> auth_db
    auth_svc --> redis
    diary_svc[diary-service] --> diary_db
    search_svc[search-service] --> es
    storage_svc[storage-service] --> minio

    diary_svc -.->|user_id, audio_file_id| auth_db
    diary_svc -.->|индексация| es
    diary_svc -.->|audio_file_id| minio
```

> **search_db**: таблица `search_index_meta` — по архитектуре (`projstaff.txt`). Контейнер есть в Docker; **миграций в Go пока нет**, search-service в рантайме ходит только в Elasticsearch.

---

## 1. PostgreSQL — `auth_db` (auth-service)

**Контейнер:** `postgres-auth` · **Порт:** 5432  
**Миграция:** `backend/auth-service/migrations/001_create_users_table.go`

```mermaid
erDiagram
    users {
        varchar id PK "UUID"
        varchar email UK "UNIQUE NOT NULL"
        varchar password_hash "bcrypt"
        varchar username "NOT NULL"
        timestamp created_at "DEFAULT now()"
        timestamp updated_at "DEFAULT now()"
    }
```

| Индекс | Поля |
|--------|------|
| `idx_users_email` | `email` |

**Связи:** таблица одна; внешних ключей нет. `id` используется в других сервисах как логическая ссылка (`user_id`).

---

## 2. PostgreSQL — `diary_db` (diary-service)

**Контейнер:** `postgres-diary` · **Порт:** 5433 (host) → 5432  
**Миграция:** `backend/diary-service/migrations/001_create_entries_table.go`

```mermaid
erDiagram
    diary_entries {
        varchar id PK "UUID"
        varchar user_id "NOT NULL → users.id (логически)"
        varchar title "max 500"
        varchar audio_file_id "NOT NULL → MinIO object"
        int duration_seconds "NOT NULL"
        text transcription "nullable"
        jsonb segments "nullable, массив сегментов"
        varchar language "nullable"
        varchar sentiment "nullable"
        text_array emotions "PostgreSQL TEXT[]"
        text_array keywords "TEXT[]"
        text_array tags "TEXT[]"
        text summary "nullable"
        int status "NOT NULL DEFAULT 0"
        timestamp created_at "DEFAULT now()"
        timestamp updated_at "DEFAULT now()"
    }
```

| Индекс | Поля |
|--------|------|
| `idx_entries_user_id` | `user_id` |
| `idx_entries_created_at` | `created_at` |
| `idx_entries_status` | `status` |

### Поле `status` (enum в коде)

| Значение | Константа | Смысл |
|----------|-----------|--------|
| 0 | `StatusUploaded` | Загружено |
| 1 | `StatusTranscribing` | Транскрипция |
| 2 | `StatusTranscribed` | Транскрибировано |
| 3 | `StatusAnalyzing` | NLP-анализ |
| 4 | `StatusCompleted` | Готово |
| 5 | `StatusFailed` | Ошибка |

### JSONB `segments` (элемент массива)

```json
{
  "StartTimeMs": 0,
  "EndTimeMs": 1500,
  "Text": "фрагмент текста"
}
```

*(сериализация через `encoding/json` без тегов в `domain.TranscriptionSegment`)*

---

## 3. Логическая связь между сервисами

Между БД **нет FK** — связь только по строковым ID:

```mermaid
erDiagram
    users ||--o{ diary_entries : "user_id = users.id"
    diary_entries ||--o| minio_objects : "audio_file_id + user_id"
    diary_entries ||--o| es_documents : "entry_id = diary_entries.id"

    users {
        varchar id PK
    }
    diary_entries {
        varchar id PK
        varchar user_id
        varchar audio_file_id
    }
    minio_objects {
        string path PK "{user_id}/{file_id}"
    }
    es_documents {
        keyword entry_id PK
        keyword user_id
    }
```

---

## 4. Redis — сессии (auth-service)

Не реляционная БД; схема ключей из `session_repository.go`:

```mermaid
flowchart LR
    subgraph Keys["Ключи Redis"]
        A["session:access:{token}<br/>STRING, TTL 24h"]
        R["session:refresh:{token}<br/>STRING, TTL 7d"]
        U["user:sessions:{user_id}<br/>SET of access tokens"]
    end

    U --> A
```

**Значение** `session:access:*` и `session:refresh:*` — JSON:

```json
{
  "UserID": "...",
  "AccessToken": "...",
  "RefreshToken": "...",
  "ExpiresAt": "...",
  "CreatedAt": "..."
}
```

---

## 5. Elasticsearch — индекс `diary_entries`

**Сервис:** search-service · **Создание mapping:** `search_service.go`

```mermaid
erDiagram
  diary_entries_index {
    keyword entry_id PK "_id документа"
    keyword user_id "фильтр по пользователю"
    text title "полнотекстовый поиск"
    text transcription "поиск + highlight"
    keyword sentiment "фильтр"
    keyword emotions "фильтр, массив"
    keyword keywords "не в фильтрах UI"
    keyword tags "фильтр"
    long created_at "сортировка, range"
  }
```

Денормализованная копия части полей из `diary_entries` (PostgreSQL) для поиска. Обновление — через gRPC `IndexEntry` / `UpdateEntry` / `DeleteEntry`.

---

## 6. MinIO — объекты (storage-service)

**Bucket:** `voice-diary-audio` (из конфига)  
**Путь объекта:** `{user_id}/{file_id}`

```mermaid
flowchart TB
    bucket[voice-diary-audio]
    bucket --> o1["user-uuid-1 / file-uuid-a.opus"]
    bucket --> o2["user-uuid-1 / file-uuid-b.webm"]
    bucket --> o3["user-uuid-2 / file-uuid-c.mp3"]
```

`diary_entries.audio_file_id` хранит `file_id`; полный путь в MinIO = `user_id` + `audio_file_id`.

---

## Сводная таблица

| Хранилище | Что хранит | Сервис |
|-----------|------------|--------|
| `auth_db.users` | Учётные записи | auth-service |
| Redis | JWT-сессии | auth-service |
| `diary_db.diary_entries` | Записи дневника + NLP | diary-service |
| Elasticsearch `diary_entries` | Поисковый индекс | search-service |
| MinIO bucket | Аудиофайлы | storage-service |
| `search_db.search_index_meta` | Метаданные индекса ES | search-service (план) |
