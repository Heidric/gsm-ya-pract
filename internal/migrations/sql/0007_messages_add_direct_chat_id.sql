-- +goose Up
ALTER TABLE messages ADD COLUMN IF NOT EXISTS direct_chat_id uuid REFERENCES direct_chats(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS i_messages_chat_created ON messages(direct_chat_id, created_at DESC);
CREATE INDEX IF NOT EXISTS i_messages_chat_id_seq ON messages(direct_chat_id, id DESC);

ALTER TABLE messages ALTER COLUMN direct_chat_id SET NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS i_messages_chat_id_seq;
DROP INDEX IF EXISTS i_messages_chat_created;
ALTER TABLE messages DROP COLUMN IF EXISTS direct_chat_id;
