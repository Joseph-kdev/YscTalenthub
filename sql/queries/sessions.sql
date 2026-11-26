-- name: AddToSessions :exec
INSERT INTO sessions (id, user_id, data, created_at, last_activity_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET user_id = EXCLUDED.user_id, data = EXCLUDED.data, last_activity_at = EXCLUDED.last_activity_at;

-- name: GetSession :one
SELECT * FROM sessions
WHERE sessions.id = $1;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions
WHERE last_activity_at < sqlc.arg(idle_cutoff)
OR created_at < sqlc.arg(absolute_cutoff);