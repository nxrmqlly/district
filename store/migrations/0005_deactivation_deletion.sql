
-- +goose Up

ALTER TABLE users
    ADD COLUMN deactivated_at TIMESTAMPTZ;

ALTER TABLE users
    ALTER COLUMN username DROP NOT NULL,
    ALTER COLUMN email DROP NOT NULL,
    ALTER COLUMN passwd_hash DROP NOT NULL;

-- user not both deactivated + deleted
ALTER TABLE users
    ADD CONSTRAINT users_account_state CHECK (
        deleted_at IS NULL OR deactivated_at IS NULL
    );

-- deleted users -> PII scrub

ALTER TABLE users
    ADD CONSTRAINT users_deletion_integrity CHECK (
        (
            deleted_at IS NULL
            AND username IS NOT NULL
            AND email IS NOT NULL
            AND passwd_hash IS NOT NULL
        )
        OR
        (
            deleted_at IS NOT NULL
            AND username IS NULL
            AND email IS NULL
            AND passwd_hash IS NULL
        )
    );

-- deactivated accounts retain username/email

ALTER TABLE users
    DROP CONSTRAINT users_username_key;

ALTER TABLE users
    DROP CONSTRAINT users_email_key;

DROP INDEX users_username_lower_idx;

CREATE UNIQUE INDEX users_username_lower_idx
    ON users (lower(username))
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX users_email_lower_idx
    ON users (lower(email))
    WHERE deleted_at IS NULL;


-- +goose Down

DROP INDEX users_email_lower_idx;
DROP INDEX users_username_lower_idx;

ALTER TABLE users
    ADD CONSTRAINT users_username_key UNIQUE (username);

ALTER TABLE users
    ADD CONSTRAINT users_email_key UNIQUE (email);

CREATE UNIQUE INDEX users_username_lower_idx
    ON users (lower(username));

ALTER TABLE users
    DROP CONSTRAINT users_deletion_integrity;

ALTER TABLE users
    DROP CONSTRAINT users_account_state;

ALTER TABLE users
    ALTER COLUMN username SET NOT NULL,
    ALTER COLUMN email SET NOT NULL,
    ALTER COLUMN passwd_hash SET NOT NULL;

ALTER TABLE users
    DROP COLUMN deactivated_at;
