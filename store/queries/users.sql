-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE lower(username) = lower(sqlc.arg(username)::text);

-- name: NewUser :one
INSERT INTO users (username, email, passwd_hash)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByLogin :one
SELECT * FROM users
WHERE lower(email) = lower(sqlc.arg(login)::text)
    OR lower(username) = lower(sqlc.arg(login)::text);

-- name: ReconcileUserKarma :exec
UPDATE users u
SET karma = (
    COALSESCE((
        SELECT SUM(pv.value)
        FROM posts p
        JOIN post_votes pv ON p.id = pv.post_id
        WHERE p.author_id = $1
    ), 0)
    +
    COALSESCE((
        SELECT SUM(cv.value)
        FROM comments c
        JOIN comment_votes cv ON c.id = cv.comment_id
        WHERE c.author_id = $1
    ), 0)
)
WHERE u.id = $1;

-- name: SetUserBio :exec
UPDATE users SET bio = $2 WHERE id = $1;

-- name: UpdateUserEmail :exec
UPDATE users SET email = $2 WHERE id = $1;
-- name: DeactivateUser :execrows
UPDATE users
SET deactivated_at = NOW()
WHERE id = $1
  AND deleted_at IS NULL
  AND deactivated_at IS NULL;

-- name: ReactivateUser :execrows
UPDATE users
SET deactivated_at = NULL
WHERE id = $1
  AND deleted_at IS NULL
  AND deactivated_at IS NOT NULL;

-- name: ScrubDeactivatedUsers :many
UPDATE users
SET deleted_at = NOW(),
    deactivated_at = NULL,
    username = NULL,
    email = NULL,
    passwd_hash = NULL,
    bio = ''
WHERE deactivated_at IS NOT NULL
  AND deactivated_at < sqlc.arg(cutoff)::timestamptz
  AND deleted_at IS NULL
RETURNING id;
