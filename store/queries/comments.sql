-- name: GetCommentsByPost :many
SELECT
    c.*,
    (CASE WHEN u.deactivated_at IS NULL AND u.deleted_at IS NULL THEN u.username ELSE '[deleted]' END)::text AS author_username,
    COALESCE(cv.value,0)::SMALLINT as user_vote
FROM comments c
JOIN users u ON u.id = c.author_id
LEFT JOIN comment_votes cv
    ON cv.comment_id = c.id
    AND cv.voter_id = sqlc.narg(voter_id)::UUID
WHERE c.post_id = $1
ORDER BY c.score DESC, c.created_at DESC, c.id ASC;

-- name: CreateComment :one
INSERT INTO comments
(post_id, parent_id, author_id, body)
SELECT $1, $2, $3, $4     -- creates a custom row here
WHERE $2::BIGINT IS NULL  -- stop here if parent comment
OR EXISTS (
    SELECT 1              -- discard, returns true if succeeds
    FROM comments
    WHERE id = $2::BIGINT --  check if the parent comment exists on the post
        AND post_id = $1
        AND deleted_at IS NULL
)
RETURNING *;

-- name: EditComment :one
UPDATE comments
    SET body = $1,
        edited_at = NOW()
WHERE id = sqlc.arg(comment_id)::bigint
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

-- name: GetComment :one
SELECT
    c.*,
    (CASE WHEN u.deactivated_at IS NULL AND u.deleted_at IS NULL THEN u.username ELSE '[deleted]' END)::text AS author_username
FROM comments c
LEFT JOIN users u ON u.id = c.author_id
WHERE c.id = $1
    AND c.deleted_at IS NULL;

-- name: SoftDeleteComment :execrows
UPDATE comments
SET deleted_at = NOW()
WHERE id = sqlc.arg(comment_id)::bigint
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

-- name: CleanupHardDeleteEligibleComments :execrows
DELETE FROM comments c
WHERE c.deleted_at IS NOT NULL
  AND c.deleted_at < sqlc.arg(cutoff)::timestamptz
  AND c.score = 0
  AND NOT EXISTS (SELECT 1 FROM comments r WHERE r.parent_id = c.id);

-- name: CleanupScrubDeletedComments :execrows
UPDATE comments
SET body = NULL
WHERE deleted_at IS NOT NULL
  AND deleted_at < sqlc.arg(cutoff)::timestamptz
  AND body IS NOT NULL;

-- name: HasCommentReplies :one
SELECT EXISTS (
    SELECT 1 FROM comments WHERE parent_id = $1
);

-- name: LockComment :one
SELECT *
FROM comments
WHERE id = $1
  AND post_id = $2
  AND deleted_at IS NULL
FOR UPDATE;

-- name: UpsertCommentVote :one
WITH target_comment AS (
    SELECT id, author_id
    FROM comments c
    WHERE
        c.id = @comment_id
        AND c.author_id != @voter_id
        AND c.deleted_at IS NULL
),
old_vote AS (
    SELECT value
    FROM comment_votes
    WHERE comment_id = @comment_id AND voter_id = @voter_id
),
upserted AS (
    INSERT INTO comment_votes (comment_id, voter_id, value)
    SELECT id, @voter_id, @value
    FROM target_comment
    ON CONFLICT (comment_id, voter_id)
    DO UPDATE SET value = EXCLUDED.value
    WHERE comment_votes.value IS DISTINCT FROM EXCLUDED.value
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
updated_comment AS (
    UPDATE comments
    SET score = score + (SELECT diff from delta_calc)
    WHERE id = @comment_id AND (SELECT diff FROM delta_calc) != 0
    RETURNING author_id, score
)
SELECT COALESCE(
    (SELECT score FROM updated_comment),
    (SELECT score FROM comments c WHERE c.id = @comment_id)
)::BIGINT AS new_comment_score,
(SELECT diff FROM delta_calc)::SMALLINT AS applied_delta;

-- name: DeleteCommentVote :one
WITH target_comment AS (
    SELECT id
    FROM comments c
    WHERE c.id = @comment_id
      AND c.deleted_at IS NULL
),
deleted AS (
    DELETE FROM comment_votes
    WHERE comment_id = @comment_id
        AND voter_id = @voter_id
        AND EXISTS (SELECT 1 FROM target_comment)
    RETURNING value
),
updated_comment AS (
    UPDATE comments c
    SET score = c.score - (SELECT value FROM deleted)
    WHERE c.id = @comment_id
        AND EXISTS (SELECT 1 FROM deleted)
    RETURNING c.author_id, c.score
)
SELECT
    COALESCE(
        (SELECT score FROM updated_comment),
        (SELECT score FROM comments c WHERE c.id = @comment_id)
    )::BIGINT AS new_comment_score,
    COALESCE(
        (SELECT -value FROM deleted),
        0
    )::SMALLINT AS applied_delta;
