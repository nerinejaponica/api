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
