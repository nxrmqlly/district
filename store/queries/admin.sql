-- name: GetModerators :many
SELECT id, username, role FROM users
WHERE role IN ('moderator', 'admin')
    AND deleted_at IS NULL
ORDER BY username;

-- name: PromoteUserByUsername :execrows
UPDATE users SET role = 'moderator'
WHERE lower(username) = lower($1)
    AND role = 'user'
    AND deleted_at IS NULL;

-- name: DemoteUser :execrows
UPDATE users SET role = 'user'
WHERE id = $1
    AND role = 'moderator'
    AND deleted_at IS NULL;

-- name: AddAdmin :execrows
UPDATE users
SET role = 'admin'
WHERE lower(username) = lower($1)
    AND deleted_at IS NULL
    AND role <> 'admin';

-- name: RemoveAdmin :execrows
UPDATE users
SET role = 'user'
WHERE lower(username) = lower($1)
    AND deleted_at IS NULL
    AND role = 'admin';
