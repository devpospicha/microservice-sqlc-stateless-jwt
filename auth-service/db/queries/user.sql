-- name: GetUserByUsername :one
SELECT * FROM system_user
WHERE username = ? LIMIT 1;

-- name: CreateUser :exec
INSERT INTO system_user (
    id, username, password, first_name, last_name, email, status, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, NOW());
-- name: AuthLogin :one 
SELECT * FROM system_user 
WHERE username = ? AND password =? LIMIT 1