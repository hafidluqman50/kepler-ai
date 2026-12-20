-- keplerai initial schema. Apply with: psql "$DATABASE_URL" -f migrations/001_initial_schema.sql

-- ─── users ────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username      VARCHAR(32)  NOT NULL UNIQUE,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    is_adult      BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ─── personas (who the user is inside a story) ────────────────────────────────
CREATE TABLE IF NOT EXISTS personas (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name        VARCHAR(60)  NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    avatar_url  TEXT,
    is_default  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS personas_user_idx ON personas(user_id);
-- At most one default persona per user.
CREATE UNIQUE INDEX IF NOT EXISTS personas_one_default_idx ON personas(user_id) WHERE is_default;

-- ─── characters ───────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS characters (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    creator_id         BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name               VARCHAR(80)  NOT NULL,
    tagline            VARCHAR(160) NOT NULL DEFAULT '',
    description_md     TEXT         NOT NULL DEFAULT '',  -- public page, markdown + images
    personality        TEXT         NOT NULL DEFAULT '',  -- permanent prompt section
    scenario           TEXT         NOT NULL DEFAULT '',  -- permanent prompt section
    example_dialogue   TEXT         NOT NULL DEFAULT '',
    avatar_url         TEXT,
    cover_url          TEXT,
    tags               TEXT[]       NOT NULL DEFAULT '{}',
    is_public          BOOLEAN      NOT NULL DEFAULT FALSE,
    definition_visible BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS characters_public_idx ON characters(is_public, updated_at DESC);
CREATE INDEX IF NOT EXISTS characters_tags_idx ON characters USING GIN(tags);

-- ─── character_greetings (initial messages, 1..n) ─────────────────────────────
CREATE TABLE IF NOT EXISTS character_greetings (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    character_id BIGINT  NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    position     INT     NOT NULL,
    content      TEXT    NOT NULL,
    UNIQUE (character_id, position)
);

-- ─── lorebook_entries ─────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS lorebook_entries (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    character_id  BIGINT       NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    title         VARCHAR(120) NOT NULL,
    keys          TEXT[]       NOT NULL DEFAULT '{}',
    content       TEXT         NOT NULL,
    always_active BOOLEAN      NOT NULL DEFAULT FALSE,
    position      INT          NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS lorebook_character_idx ON lorebook_entries(character_id);

-- ─── chats (one conversation + its generation settings) ──────────────────────
CREATE TABLE IF NOT EXISTS chats (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id            BIGINT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    character_id       BIGINT        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    persona_id         BIGINT        REFERENCES personas(id) ON DELETE SET NULL,
    title              VARCHAR(120)  NOT NULL DEFAULT '',
    temperature        NUMERIC(4,2)  NOT NULL DEFAULT 0.90,
    max_tokens         INT           NOT NULL DEFAULT 600,
    context_size       INT           NOT NULL DEFAULT 32000,
    top_p              NUMERIC(4,2)  NOT NULL DEFAULT 0.95,
    top_k              INT           NOT NULL DEFAULT 0,
    repetition_penalty NUMERIC(4,2)  NOT NULL DEFAULT 1.10,
    frequency_penalty  NUMERIC(4,2)  NOT NULL DEFAULT 0,
    author_note        TEXT          NOT NULL DEFAULT '',
    author_note_depth  INT           NOT NULL DEFAULT 4,
    reply_length       VARCHAR(10)   NOT NULL DEFAULT 'medium'
                           CHECK (reply_length IN ('short', 'medium', 'long')),
    memory_summary     TEXT          NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS chats_user_idx ON chats(user_id, updated_at DESC);

-- ─── chat_messages ────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS chat_messages (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    chat_id    BIGINT      NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    role       VARCHAR(10) NOT NULL CHECK (role IN ('user', 'assistant')),
    content    TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS chat_messages_chat_idx ON chat_messages(chat_id, id);

-- ─── memory_entries (MEM-xxx facts the character keeps per chat) ──────────────
CREATE TABLE IF NOT EXISTS memory_entries (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    chat_id    BIGINT      NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    content    TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS memory_entries_chat_idx ON memory_entries(chat_id);
