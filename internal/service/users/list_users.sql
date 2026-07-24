-- name: UsersServiceListUsers :many
SELECT id, name, email, created_at, updated_at
FROM users
ORDER BY created_at ASC;
