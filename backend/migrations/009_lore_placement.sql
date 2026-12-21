-- Lore placement per script: 'world' keeps lore in the World info section of
-- the system message; 'chat' inserts it insert_depth messages before the end
-- of the history, close to the turn being written.
BEGIN;

ALTER TABLE scripts
    ADD COLUMN IF NOT EXISTS lore_placement VARCHAR(8) NOT NULL DEFAULT 'world'
        CHECK (lore_placement IN ('world', 'chat')),
    ADD COLUMN IF NOT EXISTS insert_depth SMALLINT NOT NULL DEFAULT 2
        CHECK (insert_depth BETWEEN 0 AND 10);

COMMIT;
