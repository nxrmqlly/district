-- +goose Up
ALTER TABLE comments
    ADD COLUMN edited_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE comments
    DROP COLUMN edited_at;
