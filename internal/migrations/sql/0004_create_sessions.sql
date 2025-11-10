-- +goose Up
CREATE TABLE IF NOT EXISTS sessions (
    sid              uuid        PRIMARY KEY,
    user_id          uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_hash     bytea       NOT NULL,
    user_agent       text,
    ip               inet,
    created_at       timestamptz NOT NULL DEFAULT now(),
    last_seen_at     timestamptz NOT NULL DEFAULT now(),
    expires_at       timestamptz NOT NULL,
    revoked_at       timestamptz
);

CREATE UNIQUE INDEX IF NOT EXISTS u_sessions_sid ON sessions(sid);
CREATE INDEX IF NOT EXISTS i_sessions_user ON sessions(user_id);
CREATE INDEX IF NOT EXISTS i_sessions_valid ON sessions(user_id, revoked_at, expires_at);

-- +goose Down
DROP INDEX IF EXISTS i_sessions_valid;
DROP INDEX IF EXISTS i_sessions_user;
DROP INDEX IF EXISTS u_sessions_sid;
DROP TABLE IF EXISTS sessions;
