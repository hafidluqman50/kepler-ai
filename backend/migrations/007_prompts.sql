-- 007: named prompts per user, one active. Copies each LLM profile's custom
-- prompt into the new table; llm_profiles.custom_prompt is no longer used.
BEGIN;

CREATE TABLE IF NOT EXISTS prompts (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT        NOT NULL,
    content    TEXT        NOT NULL,
    is_active  BOOLEAN     NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS prompts_user_idx ON prompts(user_id, updated_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS prompts_one_active_idx ON prompts(user_id) WHERE is_active;

INSERT INTO prompts (user_id, title, content, is_active, created_at, updated_at)
SELECT user_id, LEFT(name, 73) || ' prompt', custom_prompt, is_active, created_at, updated_at
FROM llm_profiles
WHERE BTRIM(custom_prompt) <> '';

COMMIT;
