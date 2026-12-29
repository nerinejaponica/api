-- name: GetAdminByEmail :one
SELECT * FROM admin_users WHERE email = sqlc.arg(email);

-- name: CreateAdmin :one
INSERT INTO admin_users (email, password_hash)
VALUES (sqlc.arg(email), sqlc.arg(password_hash))
RETURNING *;

-- name: CreateLoginAttempt :exec
INSERT INTO login_attempts (email) VALUES (sqlc.arg(email));

-- name: CountLoginAttempts :one
SELECT count(*) FROM login_attempts
WHERE email = sqlc.arg(email) AND attempted_at >= sqlc.arg(since)::timestamptz;

-- name: DeleteLoginAttempts :exec
DELETE FROM login_attempts WHERE email = sqlc.arg(email);

-- name: DeleteOldLoginAttempts :exec
DELETE FROM login_attempts WHERE attempted_at < sqlc.arg(before)::timestamptz;

-- name: GetAdminPasswordChangedAt :one
SELECT password_changed_at FROM admin_users WHERE id = sqlc.arg(id);

-- name: SavePasswordResetToken :execrows
INSERT INTO password_reset_tokens (admin_id, token_hash, expires_at, created_at)
VALUES (sqlc.arg(admin_id), sqlc.arg(token_hash), sqlc.arg(expires_at), sqlc.arg(created_at))
ON CONFLICT (admin_id) DO UPDATE
SET token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at, created_at = EXCLUDED.created_at
WHERE password_reset_tokens.created_at <= sqlc.arg(cooldown_before)::timestamptz;

-- name: ResetAdminPassword :one
WITH used AS (
    DELETE FROM password_reset_tokens
    WHERE token_hash = sqlc.arg(token_hash) AND expires_at > sqlc.arg(changed_at)::timestamptz
    RETURNING admin_id
)
UPDATE admin_users
SET password_hash = sqlc.arg(password_hash), password_changed_at = sqlc.arg(changed_at)::timestamptz
FROM used
WHERE admin_users.id = used.admin_id
RETURNING admin_users.email;
