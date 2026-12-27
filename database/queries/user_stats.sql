-- name: GetUserStats :one
SELECT * FROM user_stats WHERE user_id = ?;

-- name: AddUserStats :one
-- Adds the results of a game to the totals.
UPDATE user_stats SET
    games_played      = games_played + sqlc.arg(games_played),
    games_won         = games_won + sqlc.arg(games_won),
    games_lost        = games_lost + sqlc.arg(games_lost),
    bankruptcies      = bankruptcies + sqlc.arg(bankruptcies),
    properties_bought = properties_bought + sqlc.arg(properties_bought),
    rent_collected    = rent_collected + sqlc.arg(rent_collected),
    rent_paid         = rent_paid + sqlc.arg(rent_paid)
WHERE user_id = sqlc.arg(user_id)
RETURNING *;
