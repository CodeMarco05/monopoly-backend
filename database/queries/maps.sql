-- name: CreateMap :one
INSERT INTO maps (id, owner_id, name, public, definition)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: GetMap :one
SELECT * FROM maps WHERE id = ?;

-- name: ListVisibleMaps :many
SELECT id, owner_id, name, public, updated_at FROM maps
WHERE public OR owner_id = ?
ORDER BY name;

-- name: UpdateMap :one
UPDATE maps SET name = ?, public = ?, definition = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND owner_id = ?
RETURNING *;

-- name: DeleteMap :execrows
DELETE FROM maps WHERE id = ? AND owner_id = ?;
