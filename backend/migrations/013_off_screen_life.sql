-- Whether people who are not in the scene keep acting on their own. The notes
-- themselves are part of chat_messages.scene, per version of a reply.
BEGIN;

ALTER TABLE chats
    ADD COLUMN IF NOT EXISTS off_screen BOOLEAN NOT NULL DEFAULT false;

COMMIT;
