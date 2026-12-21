-- Memory compaction and token usage.
-- memory_entries now holds facts and chapters (summaries of compacted
-- message ranges); chats track what is compacted and the usage of summary
-- calls; chat_messages keep the provider's token usage per reply.
BEGIN;

ALTER TABLE memory_entries
    ADD COLUMN IF NOT EXISTS kind VARCHAR(8) NOT NULL DEFAULT 'fact'
        CHECK (kind IN ('fact', 'chapter')),
    ADD COLUMN IF NOT EXISTS source VARCHAR(8) NOT NULL DEFAULT 'user'
        CHECK (source IN ('user', 'auto')),
    ADD COLUMN IF NOT EXISTS from_message BIGINT,
    ADD COLUMN IF NOT EXISTS to_message BIGINT,
    ADD COLUMN IF NOT EXISTS position INT NOT NULL DEFAULT 0;

ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS auto_memory BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS compacted_until BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS memory_usage JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE chat_messages
    ADD COLUMN IF NOT EXISTS usage JSONB NOT NULL DEFAULT '{}'::jsonb;

COMMIT;
