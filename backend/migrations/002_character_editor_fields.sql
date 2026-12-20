-- Character editor parity: chat name and content rating.
ALTER TABLE characters
    ADD COLUMN IF NOT EXISTS chat_name      VARCHAR(80) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS content_rating VARCHAR(10) NOT NULL DEFAULT 'limited'
        CHECK (content_rating IN ('limited', 'limitless'));

CREATE INDEX IF NOT EXISTS characters_rating_idx ON characters(content_rating);
