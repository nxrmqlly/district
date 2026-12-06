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