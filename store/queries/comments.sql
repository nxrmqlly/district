-- name: GetCommentsByPost :many
SELECT c.*, u.username AS author_username
FROM comments c
JOIN users u ON u.id = c.author_id
WHERE c.post_id = $1
ORDER BY c.created_at DESC, c.id ASC;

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
)
RETURNING *;

-- name: EditComment :one
UPDATE comments
    SET body = $3,
        edited_at = NOW()
WHERE id = $1
    AND author_id = $2
    AND deleted_at IS NULL
RETURNING *;

-- name: GetCommentForEdit :one
SELECT c.*, u.username as author_username
FROM comments c
LEFT JOIN users u ON u.id = c.author_id
WHERE c.id = $1
    AND c.deleted_at IS NULL;

-- name: SoftDeleteComment :execrows
UPDATE comments
SET deleted_at = NOW(),
    body = NULL
WHERE id = $1
  AND author_id = $2
  AND deleted_at IS NULL;

-- name: HardDeleteComment :execrows
DELETE FROM comments
WHERE id = $1
    AND author_id = $2
    AND deleted_at IS NULL;

-- name: HasCommentReplies :one
SELECT EXISTS (
    SELECT 1 FROM comments WHERE parent_id = $1
);

-- name: LockCommentForReply :one
SELECT id
FROM comments
WHERE id = $1
  AND post_id = $2
  AND deleted_at IS NULL
FOR UPDATE;

-- name: GetCommentPostID :one
SELECT post_id FROM comments WHERE id = $1;

-- name: LockCommentForDelete :one
SELECT id, author_id
FROM comments
WHERE id = $1
  AND post_id = $2
  AND deleted_at IS NULL
FOR UPDATE;

-- name: UpsertCommentVote :one
WITH target_comment AS (
    SELECT id, author_id
    FROM comments c
    WHERE c.id = @comment_id AND c.author_id != @voter_id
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
),
updated_user AS (
    UPDATE users
    SET karma = karma + (SELECT diff FROM delta_calc)
    WHERE id = (SELECT author_id FROM updated_comment)
)
SELECT COALESCE(
    (SELECT score FROM updated_comment),
    (SELECT score FROM comments c WHERE c.id = @comment_id)
) AS new_comment_score,
(SELECT diff FROM delta_calc)::int AS applied_delta;
