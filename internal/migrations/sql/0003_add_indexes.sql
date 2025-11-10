-- +goose Up
CREATE INDEX IF NOT EXISTS i_users_login ON users (login);
CREATE INDEX IF NOT EXISTS i_users_email ON users (email);

-- +goose Down
DROP INDEX IF EXISTS i_users_email;
DROP INDEX IF EXISTS i_users_login;
