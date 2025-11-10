-- +goose Up
CREATE TABLE IF NOT EXISTS messages (
    uuid         uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    id           bigserial NOT NULL,
    sender_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text         text NOT NULL,
    file         text,
    file_preview text,
    file_type    text,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS u_messages_uuid ON messages(uuid);
CREATE INDEX IF NOT EXISTS i_messages_id ON messages(id);
CREATE INDEX IF NOT EXISTS i_messages_sender_created ON messages(sender_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS i_messages_sender_created;
DROP INDEX IF EXISTS i_messages_id;
DROP INDEX IF EXISTS u_messages_uuid;
DROP TABLE IF EXISTS messages;
