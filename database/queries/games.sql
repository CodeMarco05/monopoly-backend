-- name: CreateGame :one
INSERT INTO games (id, name, owner_id, password_hash, max_players, map_id, board, join_code)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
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

-- name: ListStatesAfter :many
SELECT * FROM game_states WHERE game_id = ? AND version > ? ORDER BY version;

-- name: ListPlayerProfiles :many
SELECT users.id, users.username, users.display_name, game_players.seat
FROM game_players
JOIN users ON users.id = game_players.user_id
WHERE game_players.game_id = ?
ORDER BY game_players.seat;

-- name: DeleteGame :exec
-- Players and states go with it.
DELETE FROM games WHERE id = ?;

-- name: SetJoinCode :exec
UPDATE games SET join_code = ? WHERE id = ?;

-- name: GetGameByCode :one
SELECT * FROM games WHERE join_code = ?;

-- name: RemovePlayer :exec
DELETE FROM game_players WHERE game_id = ? AND user_id = ?;
