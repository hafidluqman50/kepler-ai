-- Where the scene is, when, and who is present, as of one reply.
-- chats keep the owner's choice; chat_messages keep the status of the shown
-- version (each version keeps its own inside swipes). NULL means none yet.
BEGIN;

ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS scene_status BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE chat_messages
    ADD COLUMN IF NOT EXISTS scene JSONB;

COMMIT;
