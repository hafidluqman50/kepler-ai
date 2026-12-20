-- 005: per-chat thinking mode, saved reasoning, reply swipes and truncation.
ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS reasoning TEXT NOT NULL DEFAULT 'off'
        CHECK (reasoning IN ('off', 'low', 'medium', 'high'));

ALTER TABLE chat_messages
    ADD COLUMN IF NOT EXISTS reasoning   TEXT    NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS truncated   BOOLEAN NOT NULL DEFAULT false,
    -- Every version of an assistant reply: [{content, reasoning, truncated}].
    -- Empty means one version, the row itself. content/reasoning/truncated
    -- always mirror swipes[swipe_index].
    ADD COLUMN IF NOT EXISTS swipes      JSONB   NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS swipe_index INT     NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS chats_user_character_idx ON chats(user_id, character_id, updated_at DESC);
