-- The character texts first after a silence.
-- chats keep the owner's choice, the message whose silence was already
-- handled, and how far the owner has read; chat_messages keep how long the
-- silence was when the character wrote on its own.
BEGIN;

ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS nudge_after_hours SMALLINT NOT NULL DEFAULT 0
        CHECK (nudge_after_hours IN (0, 6, 24, 72)),
    ADD COLUMN IF NOT EXISTS nudged_for BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS read_until BIGINT NOT NULL DEFAULT 0;

ALTER TABLE chat_messages
    ADD COLUMN IF NOT EXISTS silence_hours INT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_chats_nudge ON chats (updated_at) WHERE nudge_after_hours > 0;

COMMIT;
