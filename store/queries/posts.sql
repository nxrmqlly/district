-- name: GetPost :one
SELECT p.*, u.username as author_username
FROM posts p
JOIN users u ON u.id = p.author_id
WHERE p.id = $1;

-- name: NewPost :one
INSERT INTO posts
(author_id, title, embed_url, body)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetPostsByUsername :many
SELECT p.*, u.username as author_username
FROM posts p
JOIN users u ON u.id = p.author_id
WHERE lower(u.username) = lower(sqlc.arg(username)::text)
ORDER BY p.created_at DESC;

-- name: EditPost :one
UPDATE posts
    SET title = $3,
        body = $4,
        embed_url = $5,
        edited_at = NOW()
WHERE id = $1
    AND author_id = $2
    AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeletePost :execrows
UPDATE posts
SET deleted_at = NOW(),
    title = NULL,
    body = NULL,
    embed_url = NULL
WHERE id = $1
  AND author_id = $2
  AND deleted_at IS NULL;

-- name: HardDeletePost :execrows
DELETE FROM posts
WHERE id = $1
    AND author_id = $2
    AND deleted_at IS NULL;

-- name: HasPostComments :one
SELECT EXISTS (
    SELECT 1 FROM comments WHERE post_id = $1
);

-- name: LockPost :one
SELECT id, author_id, deleted_at
FROM posts
WHERE id = $1
FOR UPDATE;
