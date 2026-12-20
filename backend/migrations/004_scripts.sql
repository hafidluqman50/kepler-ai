-- Scripts: reusable lorebooks and advanced (JavaScript) scripts that any
-- number of characters can use. Replaces per-character lorebook_entries.
BEGIN;

CREATE TABLE IF NOT EXISTS scripts (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id      BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name          VARCHAR(100) NOT NULL,
    kind          VARCHAR(10)  NOT NULL CHECK (kind IN ('lorebook', 'advanced')),
    theme         VARCHAR(16)  NOT NULL DEFAULT 'purple',
    description   VARCHAR(500) NOT NULL DEFAULT '',
    image_url     TEXT,
    -- how many recent messages are scanned for keys / passed to code
    message_depth SMALLINT     NOT NULL DEFAULT 3 CHECK (message_depth BETWEEN 1 AND 10),
    code          TEXT         NOT NULL DEFAULT '',
    is_public     BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS scripts_owner_idx ON scripts(owner_id);
CREATE INDEX IF NOT EXISTS scripts_public_idx ON scripts(updated_at DESC) WHERE is_public;

CREATE TABLE IF NOT EXISTS script_entries (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    script_id     BIGINT       NOT NULL REFERENCES scripts(id) ON DELETE CASCADE,
    title         VARCHAR(120) NOT NULL,
    keys          TEXT[]       NOT NULL DEFAULT '{}',
    content       TEXT         NOT NULL,
    always_active BOOLEAN      NOT NULL DEFAULT FALSE,
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    priority      INT          NOT NULL DEFAULT 0, -- higher goes first in the prompt
    position      INT          NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS script_entries_script_idx ON script_entries(script_id);

CREATE TABLE IF NOT EXISTS character_scripts (
    character_id BIGINT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    script_id    BIGINT NOT NULL REFERENCES scripts(id) ON DELETE CASCADE,
    position     INT    NOT NULL DEFAULT 0,
    PRIMARY KEY (character_id, script_id)
);
CREATE INDEX IF NOT EXISTS character_scripts_script_idx ON character_scripts(script_id);

-- Move every character's lorebook into a private lorebook script owned by
-- the character's creator and attach it. Message depth 4 matches the old
-- fixed scan window.
DO $$
DECLARE
    r   RECORD;
    sid BIGINT;
BEGIN
    IF to_regclass('lorebook_entries') IS NULL THEN
        RETURN;
    END IF;
    FOR r IN
        SELECT c.id, c.creator_id, c.name
        FROM characters c
        WHERE EXISTS (SELECT 1 FROM lorebook_entries l WHERE l.character_id = c.id)
    LOOP
        INSERT INTO scripts (owner_id, name, kind, message_depth, description)
        VALUES (r.creator_id, LEFT(r.name || ' · Lorebook', 100), 'lorebook', 4,
                'Dipindahkan otomatis dari lorebook karakter ' || r.name || '.')
        RETURNING id INTO sid;

        INSERT INTO script_entries (script_id, title, keys, content, always_active, position)
        SELECT sid, l.title, l.keys, l.content, l.always_active, l.position
        FROM lorebook_entries l WHERE l.character_id = r.id ORDER BY l.position, l.id;

        INSERT INTO character_scripts (character_id, script_id, position) VALUES (r.id, sid, 0);
    END LOOP;
END $$;

DROP TABLE IF EXISTS lorebook_entries;

COMMIT;
