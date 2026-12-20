-- Per-user LLM connection profiles (replaces LLM_* env vars). Each user brings
-- their own OpenAI-compatible endpoint; exactly one profile can be active.
CREATE TABLE IF NOT EXISTS llm_profiles (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id       BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name          VARCHAR(60)  NOT NULL,
    base_url      VARCHAR(500) NOT NULL,
    -- AES-256-GCM: nonce || ciphertext. NULL means the endpoint needs no key.
    api_key_enc   BYTEA,
    api_key_hint  VARCHAR(16)  NOT NULL DEFAULT '',
    model         VARCHAR(200) NOT NULL,
    custom_prompt TEXT         NOT NULL DEFAULT '',
    is_active     BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS llm_profiles_user_idx ON llm_profiles(user_id);
-- At most one active profile per user.
CREATE UNIQUE INDEX IF NOT EXISTS llm_profiles_one_active_idx ON llm_profiles(user_id) WHERE is_active;
