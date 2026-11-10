-- +goose Up
ALTER TABLE posts
    ADD COLUMN edited_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE posts
    DROP COLUMN edited_at;
