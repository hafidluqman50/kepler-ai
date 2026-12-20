-- 006: characters and chats get UUID primary keys (ids in URLs must not be
-- guessable). Existing rows keep every link: new uuid columns are added and
-- backfilled, then swapped in for the integer ones.
BEGIN;

-- 1. New ids on the parents.
ALTER TABLE characters ADD COLUMN uid UUID NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE chats      ADD COLUMN uid UUID NOT NULL DEFAULT gen_random_uuid();

-- 2. Backfill the children.
ALTER TABLE character_greetings ADD COLUMN character_uid UUID;
UPDATE character_greetings g SET character_uid = c.uid FROM characters c WHERE c.id = g.character_id;
ALTER TABLE character_scripts ADD COLUMN character_uid UUID;
UPDATE character_scripts s SET character_uid = c.uid FROM characters c WHERE c.id = s.character_id;
ALTER TABLE chats ADD COLUMN character_uid UUID;
UPDATE chats h SET character_uid = c.uid FROM characters c WHERE c.id = h.character_id;
ALTER TABLE chat_messages ADD COLUMN chat_uid UUID;
UPDATE chat_messages m SET chat_uid = h.uid FROM chats h WHERE h.id = m.chat_id;
ALTER TABLE memory_entries ADD COLUMN chat_uid UUID;
UPDATE memory_entries m SET chat_uid = h.uid FROM chats h WHERE h.id = m.chat_id;

-- 3. Drop the integer links (their FKs, unique keys and indexes go with them).
ALTER TABLE character_greetings DROP COLUMN character_id;
ALTER TABLE character_scripts   DROP COLUMN character_id;
ALTER TABLE chats               DROP COLUMN character_id;
ALTER TABLE chat_messages       DROP COLUMN chat_id;
ALTER TABLE memory_entries      DROP COLUMN chat_id;

-- 4. Swap the parents' primary keys.
ALTER TABLE characters DROP COLUMN id;
ALTER TABLE characters RENAME COLUMN uid TO id;
ALTER TABLE characters ADD PRIMARY KEY (id);
ALTER TABLE chats DROP COLUMN id;
ALTER TABLE chats RENAME COLUMN uid TO id;
ALTER TABLE chats ADD PRIMARY KEY (id);

-- 5. Rename the children's columns and restore keys, FKs and indexes.
ALTER TABLE character_greetings RENAME COLUMN character_uid TO character_id;
ALTER TABLE character_greetings ALTER COLUMN character_id SET NOT NULL;
ALTER TABLE character_greetings ADD FOREIGN KEY (character_id) REFERENCES characters(id) ON DELETE CASCADE;
ALTER TABLE character_greetings ADD UNIQUE (character_id, position);

ALTER TABLE character_scripts RENAME COLUMN character_uid TO character_id;
ALTER TABLE character_scripts ALTER COLUMN character_id SET NOT NULL;
ALTER TABLE character_scripts ADD FOREIGN KEY (character_id) REFERENCES characters(id) ON DELETE CASCADE;
ALTER TABLE character_scripts ADD PRIMARY KEY (character_id, script_id);

ALTER TABLE chats RENAME COLUMN character_uid TO character_id;
ALTER TABLE chats ALTER COLUMN character_id SET NOT NULL;
ALTER TABLE chats ADD FOREIGN KEY (character_id) REFERENCES characters(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS chats_user_character_idx ON chats(user_id, character_id, updated_at DESC);

ALTER TABLE chat_messages RENAME COLUMN chat_uid TO chat_id;
ALTER TABLE chat_messages ALTER COLUMN chat_id SET NOT NULL;
ALTER TABLE chat_messages ADD FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS chat_messages_chat_idx ON chat_messages(chat_id, id);

ALTER TABLE memory_entries RENAME COLUMN chat_uid TO chat_id;
ALTER TABLE memory_entries ALTER COLUMN chat_id SET NOT NULL;
ALTER TABLE memory_entries ADD FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS memory_entries_chat_idx ON memory_entries(chat_id);

COMMIT;
