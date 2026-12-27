-- +goose Up
ALTER TABLE user_stats ADD COLUMN games_started INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_stats ADD COLUMN dice_rolls INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_stats ADD COLUMN starts_passed INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_stats ADD COLUMN auctions_won INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_stats ADD COLUMN houses_built INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_stats ADD COLUMN taxes_paid INTEGER NOT NULL DEFAULT 0;
ALTER TABLE user_stats ADD COLUMN prison_visits INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE user_stats DROP COLUMN games_started;
ALTER TABLE user_stats DROP COLUMN dice_rolls;
ALTER TABLE user_stats DROP COLUMN starts_passed;
ALTER TABLE user_stats DROP COLUMN auctions_won;
ALTER TABLE user_stats DROP COLUMN houses_built;
ALTER TABLE user_stats DROP COLUMN taxes_paid;
ALTER TABLE user_stats DROP COLUMN prison_visits;
