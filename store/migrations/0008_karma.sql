-- +goose Up
CREATE TABLE post_votes (
    post_id    BIGINT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    voter_id   BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    value      SMALLINT NOT NULL CHECK (value IN (-1, 1)),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (post_id, voter_id)
);

ALTER TABLE posts ADD COLUMN score BIGINT NOT NULL DEFAULT 0;

CREATE TABLE comment_votes (
    comment_id    BIGINT NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    voter_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    value         SMALLINT NOT NULL CHECK (value IN (-1, 1)),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (comment_id, voter_id)
);

ALTER TABLE comments ADD COLUMN score BIGINT NOT NULL DEFAULT 0;

ALTER TABLE users ADD COLUMN karma BIGINT NOT NULL DEFAULT 0;


CREATE INDEX post_votes_voter_id_idx ON post_votes(voter_id);
CREATE INDEX comment_votes_voter_id_idx ON comment_votes(voter_id);

-- +goose Down

DROP INDEX comment_votes_voter_id_idx;
DROP INDEX post_votes_voter_id_idx;

ALTER TABLE users DROP COLUMN karma;

ALTER TABLE comments DROP COLUMN score;
DROP TABLE comment_votes;

ALTER TABLE posts DROP COLUMN score;
DROP TABLE post_votes;
