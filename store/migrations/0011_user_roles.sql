-- +goose Up
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'user'
    CHECK (role IN ('user', 'admin', 'moderator'));

ALTER TABLE users ADD COLUMN email_verified_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE users DROP COLUMN email_verified_at;
ALTER TABLE users DROP COLUMN role;
