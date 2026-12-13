-- name: GetPost :one
SELECT
    p.*,
    (CASE WHEN u.deactivated_at IS NULL AND u.deleted_at IS NULL THEN u.username ELSE '[deleted]' END)::text AS author_username,
    COALESCE(pv.value, 0)::SMALLINT AS user_vote
FROM posts p
JOIN users u ON p.author_id = u.id
LEFT JOIN post_votes pv
    ON pv.post_id = p.id
    AND pv.voter_id = sqlc.narg(voter_id)::UUID
WHERE p.id = @post_id;

-- name: NewPost :one
INSERT INTO posts
(author_id, title, embed_url, body)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetPostsByUsername :many
SELECT
    p.*,
    (CASE WHEN u.deactivated_at IS NULL AND u.deleted_at IS NULL THEN u.username ELSE '[deleted]' END)::text AS author_username
FROM posts p
JOIN users u ON u.id = p.author_id
WHERE lower(u.username) = lower(sqlc.arg(username)::text)
ORDER BY p.created_at DESC;

-- name: EditPost :one
UPDATE posts
    SET title = $1,
        body = $2,
        embed_url = $3,
        edited_at = NOW()
WHERE id = sqlc.arg(post_id)::bigint
    AND (
        author_id = sqlc.arg(author_id)::uuid
        OR EXISTS (
            SELECT 1
            FROM users u
            WHERE u.id = sqlc.arg(author_id)::uuid
              AND u.role IN ('moderator', 'admin')
        )
    )
    AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeletePost :execrows
UPDATE posts
SET deleted_at = NOW()
WHERE id = sqlc.arg(post_id)::bigint
    AND (
        author_id = sqlc.arg(author_id)::uuid
        OR EXISTS (
            SELECT 1
            FROM users u
            WHERE u.id = sqlc.arg(author_id)::uuid
              AND u.role IN ('moderator', 'admin')
        )
    )
  AND deleted_at IS NULL;

-- name: CleanupHardDeleteEligiblePosts :execrows
DELETE FROM posts p
WHERE p.deleted_at IS NOT NULL
  AND p.deleted_at < sqlc.arg(cutoff)::timestamptz
  AND p.score = 0
  AND NOT EXISTS (SELECT 1 FROM comments c WHERE c.post_id = p.id);

-- name: CleanupScrubDeletedPosts :execrows
UPDATE posts
SET title = NULL, body = NULL, embed_url = NULL
WHERE deleted_at IS NOT NULL
  AND deleted_at < sqlc.arg(cutoff)::timestamptz
  AND title IS NOT NULL;

-- name: HasPostComments :one
SELECT EXISTS (
    SELECT 1 FROM comments WHERE post_id = $1
);

-- name: LockPost :one
SELECT *
FROM posts
WHERE id = $1
FOR UPDATE;

-- name: UpsertPostVote :one
WITH target_post AS (
    SELECT id, author_id
    FROM posts p
    WHERE p.id = @post_id
        AND p.author_id != @voter_id
        AND p.deleted_at IS NULL
),
old_vote AS (
    SELECT value
    FROM post_votes
    WHERE post_id = @post_id AND voter_id = @voter_id
),
upserted AS (
    INSERT INTO post_votes (post_id, voter_id, value)
    SELECT id, @voter_id, @value
    FROM target_post
    ON CONFLICT (post_id, voter_id)
    DO UPDATE SET value = EXCLUDED.value
    WHERE post_votes.value IS DISTINCT FROM EXCLUDED.value
        RETURNING value
),
delta_calc AS (
    SELECT
    CASE
        WHEN EXISTS (SELECT 1 FROM upserted)
        THEN (SELECT value FROM upserted) - COALESCE(
            (SELECT value FROM old_vote), 0
        )
        ELSE 0
    END
        AS diff
),
updated_post AS (
    UPDATE posts
    SET score = score + (SELECT diff from delta_calc)
    WHERE id = @post_id AND (SELECT diff FROM delta_calc) != 0
    RETURNING author_id, score
)
SELECT COALESCE(
    (SELECT score FROM updated_post),
    (SELECT score FROM posts p WHERE p.id = @post_id)
)::BIGINT AS new_post_score,
(SELECT diff FROM delta_calc)::SMALLINT AS applied_delta;

-- name: DeletePostVote :one
WITH target_post AS (
    SELECT id
    FROM posts p
    WHERE p.id = @post_id
      AND p.deleted_at IS NULL
),
deleted AS (
    DELETE FROM post_votes
    WHERE post_id = @post_id
        AND voter_id = @voter_id
        AND EXISTS (SELECT 1 FROM target_post)
    RETURNING value
),
updated_post AS (
    UPDATE posts p
    SET score = p.score - (SELECT value FROM deleted)
    WHERE p.id = @post_id
        AND EXISTS (SELECT 1 FROM deleted)
    RETURNING p.author_id, p.score
)
SELECT
    COALESCE(
        (SELECT score FROM updated_post),
        (SELECT score FROM posts p WHERE p.id = @post_id)
    )::BIGINT AS new_post_score,
    COALESCE(
        (SELECT -value FROM deleted),
        0
    )::SMALLINT AS applied_delta;
