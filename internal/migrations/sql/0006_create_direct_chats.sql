-- +goose Up
CREATE TABLE IF NOT EXISTS direct_chats (
    id         uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user1_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user2_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (user1_id <> user2_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS u_direct_chats_pair
    ON direct_chats (LEAST(user1_id, user2_id), GREATEST(user1_id, user2_id));

-- +goose Down
DROP INDEX IF EXISTS u_direct_chats_pair;
DROP TABLE IF EXISTS direct_chats;
