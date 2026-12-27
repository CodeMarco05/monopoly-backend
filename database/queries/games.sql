-- name: CreateGame :one
INSERT INTO games (id, name, owner_id, password_hash, max_players, map_id, board)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetGame :one
SELECT * FROM games WHERE id = ?;

-- name: ListWaitingGames :many
SELECT * FROM games WHERE status = 'waiting' ORDER BY created_at DESC;

-- name: ListUserGames :many
-- All games a user is part of, to rejoin or replay them.
SELECT games.* FROM games
JOIN game_players ON game_players.game_id = games.id
WHERE game_players.user_id = ?
ORDER BY games.created_at DESC;

-- name: StartGame :exec
UPDATE games SET status = 'running', started_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: FinishGame :exec
UPDATE games SET status = 'finished', winner_id = ?, finished_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: AddPlayer :exec
INSERT INTO game_players (game_id, user_id, seat) VALUES (?, ?, ?);

-- name: ListPlayers :many
SELECT * FROM game_players WHERE game_id = ? ORDER BY seat;

-- name: SaveState :one
INSERT INTO game_states (game_id, version, actor_id, action, state)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: GetLatestState :one
SELECT * FROM game_states WHERE game_id = ? ORDER BY version DESC LIMIT 1;

-- name: ListStates :many
SELECT * FROM game_states WHERE game_id = ? ORDER BY version;
