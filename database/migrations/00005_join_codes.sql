-- +goose Up
ALTER TABLE games ADD COLUMN join_code TEXT;
UPDATE games SET join_code = hex(randomblob(4));
CREATE UNIQUE INDEX games_join_code ON games (join_code);

-- +goose Down
DROP INDEX games_join_code;
ALTER TABLE games DROP COLUMN join_code;
