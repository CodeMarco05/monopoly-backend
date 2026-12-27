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

-- name: CreateSystemUser :exec
INSERT INTO users (id, username, display_name) VALUES (?, 'system', 'Built-in')
ON CONFLICT (id) DO NOTHING;

-- name: UpsertPresetMap :exec
INSERT INTO maps (id, owner_id, name, public, definition)
VALUES (?, ?, ?, TRUE, ?)
ON CONFLICT (id) DO UPDATE SET
    name       = excluded.name,
    definition = excluded.definition,
    updated_at = CURRENT_TIMESTAMP
WHERE maps.name != excluded.name OR maps.definition != excluded.definition;
