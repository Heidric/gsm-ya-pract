-- +goose Up
ALTER TABLE messages
    ADD COLUMN IF NOT EXISTS "read" boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS read_at timestamptz NULL;

CREATE INDEX IF NOT EXISTS i_messages_chat_unread
    ON messages(direct_chat_id, "read", id DESC);

-- +goose Down
DROP INDEX IF EXISTS i_messages_chat_unread;

ALTER TABLE messages
    DROP COLUMN IF EXISTS read_at,
    DROP COLUMN IF EXISTS "read";
