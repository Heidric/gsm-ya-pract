-- +goose Up
-- +goose StatementBegin
BEGIN;

CREATE TABLE IF NOT EXISTS direct_calls (
    id          BIGSERIAL PRIMARY KEY,
    chat_id     UUID NOT NULL REFERENCES direct_chats(id) ON DELETE CASCADE,
    caller_id   UUID NOT NULL REFERENCES users(id),
    callee_id   UUID NOT NULL REFERENCES users(id),
    started_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_direct_calls_chat_started_desc
    ON direct_calls (chat_id, started_at DESC);

COMMIT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
BEGIN;

DROP INDEX IF EXISTS idx_direct_calls_chat_started_desc;
DROP TABLE IF EXISTS direct_calls;

COMMIT;
-- +goose StatementEnd
