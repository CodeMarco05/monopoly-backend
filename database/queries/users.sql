-- name: UpsertUser :one
-- Call on login: creates the user or refreshes the profile from the token.
INSERT INTO users (id, username, display_name)
VALUES (?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    username     = excluded.username,
    display_name = excluded.display_name,
    updated_at   = CURRENT_TIMESTAMP
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = ?;
