-- +goose Up

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.set_last_seen()
    RETURNS trigger
    LANGUAGE plpgsql
AS $func$
BEGIN
    NEW.last_seen_at = now();
    RETURN NEW;
END
$func$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS sessions_touch_last_seen ON sessions;

CREATE TRIGGER sessions_touch_last_seen
    BEFORE UPDATE ON sessions
    FOR EACH ROW
EXECUTE FUNCTION public.set_last_seen();

-- +goose Down
DROP TRIGGER IF EXISTS sessions_touch_last_seen ON sessions;

-- +goose StatementBegin
DROP FUNCTION IF EXISTS public.set_last_seen();
-- +goose StatementEnd
