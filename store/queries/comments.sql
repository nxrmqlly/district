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


-- name: GrabAllComments :many
SELECT * FROM comments;