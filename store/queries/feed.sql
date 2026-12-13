-- name: GetFrontPage :many
SELECT
    p.*,
    (CASE WHEN u.deactivated_at IS NULL AND u.deleted_at IS NULL THEN u.username ELSE '[deleted]' END)::text AS author_username,
    COALESCE(pv.value, 0)::SMALLINT AS user_vote
FROM posts p
JOIN users u ON u.id = p.author_id
LEFT JOIN post_votes pv
    ON pv.post_id = p.id
    AND pv.voter_id = sqlc.narg(voter_id)::UUID
WHERE p.deleted_at IS NULL
  AND (
      sqlc.arg(sort)::TEXT = 'new'
      OR p.created_at >= NOW() - sqlc.arg(top_window)::INTERVAL
  )
ORDER BY
    CASE WHEN sqlc.arg(sort)::TEXT = 'new'
        THEN 0
    ELSE (
        p.score::FLOAT8 * sqlc.arg(top_score_factor)::FLOAT8
    ) / POWER(
        EXTRACT(EPOCH FROM (NOW() - p.created_at)) / 3600
        + sqlc.arg(top_offset)::FLOAT8,
        sqlc.arg(top_gravity)::FLOAT8
    )
    END DESC,
    p.created_at DESC,
    p.id DESC
LIMIT sqlc.arg(page_size);
