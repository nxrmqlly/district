-- +goose Up

--   live:     deleted_at IS NULL, content present
--   deleted:  deleted_at IS NOT NULL, content present
--   scrubbed: deleted_at IS NOT NULL, content NULL

ALTER TABLE posts
    DROP CONSTRAINT posts_content_integrity;

ALTER TABLE posts
    ADD CONSTRAINT posts_content_integrity CHECK (
        (
            deleted_at IS NULL
            AND title IS NOT NULL
            AND body IS NOT NULL
            AND embed_url IS NOT NULL
        )
        OR
        (
            deleted_at IS NOT NULL
            AND title IS NULL
            AND body IS NULL
            AND embed_url IS NULL
        )
        OR
        (
            deleted_at IS NOT NULL
            AND title IS NOT NULL
            AND body IS NOT NULL
            AND embed_url IS NOT NULL
        )
    );

ALTER TABLE comments
    DROP CONSTRAINT comments_content_integrity;

ALTER TABLE comments
    ADD CONSTRAINT comments_content_integrity CHECK (
        (deleted_at IS NULL AND body IS NOT NULL)
        OR
        (deleted_at IS NOT NULL AND body IS NULL)
        OR
        (deleted_at IS NOT NULL AND body IS NOT NULL)
    );

-- +goose Down

ALTER TABLE posts
    DROP CONSTRAINT posts_content_integrity;

ALTER TABLE posts
    ADD CONSTRAINT posts_content_integrity CHECK (
        (title IS NOT NULL AND body IS NOT NULL AND embed_url IS NOT NULL)
        OR
        (deleted_at IS NOT NULL AND title IS NULL AND body IS NULL AND embed_url IS NULL)
    );

ALTER TABLE comments
    DROP CONSTRAINT comments_content_integrity;

ALTER TABLE comments
    ADD CONSTRAINT comments_content_integrity CHECK (
        (body IS NOT NULL)
        OR
        (deleted_at IS NOT NULL AND body IS NULL)
    );
