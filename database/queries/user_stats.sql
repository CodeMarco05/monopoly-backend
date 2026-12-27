-- name: GetUserStats :one
SELECT * FROM user_stats WHERE user_id = ?;

-- name: AddUserStats :one
-- Adds to the totals.
UPDATE user_stats SET
    games_played      = games_played + sqlc.arg(games_played),
    games_won         = games_won + sqlc.arg(games_won),
    games_lost        = games_lost + sqlc.arg(games_lost),
    bankruptcies      = bankruptcies + sqlc.arg(bankruptcies),
    properties_bought = properties_bought + sqlc.arg(properties_bought),
    rent_collected    = rent_collected + sqlc.arg(rent_collected),
    rent_paid         = rent_paid + sqlc.arg(rent_paid),
    games_started     = games_started + sqlc.arg(games_started),
    dice_rolls        = dice_rolls + sqlc.arg(dice_rolls),
    starts_passed     = starts_passed + sqlc.arg(starts_passed),
    auctions_won      = auctions_won + sqlc.arg(auctions_won),
    houses_built      = houses_built + sqlc.arg(houses_built),
    taxes_paid        = taxes_paid + sqlc.arg(taxes_paid),
    prison_visits     = prison_visits + sqlc.arg(prison_visits)
WHERE user_id = sqlc.arg(user_id)
RETURNING *;
