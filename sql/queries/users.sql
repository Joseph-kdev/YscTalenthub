-- name: AddUserToDb :exec
INSERT INTO users(id, email, password_hash, role, status, email_confirm_date, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (email) DO UPDATE SET status = EXCLUDED.status, email_confirm_date = EXCLUDED.email_confirm_date, updated_at = EXCLUDED.updated_at;

-- name: UpdateUserStatus :exec
UPDATE users
SET status = $1, updated_at = $2
WHERE email = $3;

-- name: GetUserPasswordHash :one
SELECT password_hash FROM users
WHERE email = $1;

-- name: UserExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE email = $1);

-- name: GetUserId :one
SELECT id FROM users
WHERE email = $1;