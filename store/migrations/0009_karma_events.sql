-- +goose Up
CREATE TABLE karma_events (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID NOT NULL REFERENCES users(id),
    delta        SMALLINT NOT NULL CHECK (delta != 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

CREATE INDEX karma_events_pending_idx
ON karma_events (created_at, id)
WHERE processed_at IS NULL;


-- +goose Down
DROP INDEX karma_events_pending_idx;
DROP TABLE karma_events;
