-- name: UpsertUserByGoogleSub :one
INSERT INTO core.users (google_sub, email, name, avatar_url, role)
VALUES (@google_sub, @email, @name, @avatar_url, @role)
ON CONFLICT (google_sub) DO UPDATE
  SET email = EXCLUDED.email, name = EXCLUDED.name, avatar_url = EXCLUDED.avatar_url,
      role = CASE WHEN EXCLUDED.role = 'admin' THEN 'admin'::core.user_role ELSE core.users.role END,
      last_login_at = now()
RETURNING *;

-- name: GetUser :one
SELECT * FROM core.users WHERE id = @id;

-- name: ListUsers :many
SELECT * FROM core.users
WHERE (created_at, id) > (@after_created_at::timestamptz, @after_id::uuid)
ORDER BY created_at, id
LIMIT @lim;

-- name: UpdateUserRoleStatus :one
UPDATE core.users SET role = @role, status = @status WHERE id = @id RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM core.users WHERE email = @email;
