-- 008: images on chat messages, web tool activity on replies and swipes,
-- a per-chat Web switch, and one Tavily key per user.
BEGIN;

ALTER TABLE chat_messages ADD COLUMN IF NOT EXISTS images JSONB NOT NULL DEFAULT '[]';
ALTER TABLE chat_messages ADD COLUMN IF NOT EXISTS tools JSONB NOT NULL DEFAULT '[]';
ALTER TABLE chats ADD COLUMN IF NOT EXISTS web_tools BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE IF NOT EXISTS web_search_keys (
    user_id    BIGINT      PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    key_enc    BYTEA       NOT NULL,
    key_hint   TEXT        NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
