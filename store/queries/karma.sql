-- name: CreateKarmaEvent :one
INSERT INTO karma_events (user_id, delta) VALUES ($1, $2)
RETURNING *;

-- name: ApplyPendingKarma :exec
WITH pending AS MATERIALIZED (
    SELECT id, user_id, delta
    FROM karma_events
    WHERE processed_at IS NULL
    ORDER BY created_at, id
    LIMIT $1
    FOR UPDATE SKIP LOCKED
),
aggregated AS (
    SELECT user_id, SUM(delta)::BIGINT AS total_delta
    FROM pending
    GROUP BY user_id
),
updated AS (
    UPDATE users u
    SET karma = u.karma + a.total_delta
    FROM aggregated a
    WHERE u.id = a.user_id
    RETURNING u.id
)
UPDATE karma_events SET processed_at = NOW()
WHERE id IN (SELECT id FROM pending)
    AND (
        SELECT COUNT(*) FROM updated
    ) >= (
        SELECT COUNT(*) FROM aggregated
    );
