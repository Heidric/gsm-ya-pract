-- +goose Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.set_updated_at()
    RETURNS trigger
    LANGUAGE plpgsql
AS $func$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END
$func$;
-- +goose StatementEnd

CREATE TABLE IF NOT EXISTS users (
     id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
     login         text NOT NULL UNIQUE,
     email         text UNIQUE,
     name          text NOT NULL DEFAULT '',
     avatar        text NOT NULL DEFAULT '',
     password_hash text NOT NULL,
     created_at    timestamptz NOT NULL DEFAULT now(),
     updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
EXECUTE FUNCTION public.set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS users_updated_at ON users;

-- +goose StatementBegin
DROP FUNCTION IF EXISTS public.set_updated_at();
-- +goose StatementEnd

DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS "uuid-ossp";
