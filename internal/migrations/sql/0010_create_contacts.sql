-- +goose Up
CREATE TABLE IF NOT EXISTS contacts (
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    contact_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT contacts_pk PRIMARY KEY (user_id, contact_id),
    CONSTRAINT contacts_self_ref CHECK (user_id <> contact_id)
);
CREATE INDEX IF NOT EXISTS idx_contacts_user_id ON contacts(user_id);
CREATE INDEX IF NOT EXISTS idx_contacts_contact_id ON contacts(contact_id);

-- +goose Down
DROP TABLE IF EXISTS contacts;
