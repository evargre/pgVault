-- name: UsersServiceDeleteUser :one
DELETE FROM users AS target_user
WHERE target_user.id = sqlc.arg('id')
  AND target_user.id <> sqlc.arg('current_user_id')
  AND (SELECT COUNT(*) FROM users) > 1
RETURNING target_user.id;
