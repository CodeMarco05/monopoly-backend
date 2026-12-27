-- +goose Up
CREATE TABLE users (
    -- The "sub" claim of the OIDC token (a UUID in Pocket ID).
    id           TEXT     PRIMARY KEY NOT NULL,
    username     TEXT     NOT NULL,
    display_name TEXT     NOT NULL DEFAULT '',
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_stats (
    user_id            TEXT    PRIMARY KEY NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    games_played       INTEGER NOT NULL DEFAULT 0 CHECK (games_played >= 0),
    games_won          INTEGER NOT NULL DEFAULT 0 CHECK (games_won >= 0),
    games_lost         INTEGER NOT NULL DEFAULT 0 CHECK (games_lost >= 0),
    bankruptcies       INTEGER NOT NULL DEFAULT 0 CHECK (bankruptcies >= 0),
    properties_bought  INTEGER NOT NULL DEFAULT 0 CHECK (properties_bought >= 0),
    rent_collected     INTEGER NOT NULL DEFAULT 0 CHECK (rent_collected >= 0),
    rent_paid          INTEGER NOT NULL DEFAULT 0 CHECK (rent_paid >= 0)
);

-- Every user gets an empty stats row.
-- +goose StatementBegin
CREATE TRIGGER users_create_stats AFTER INSERT ON users
BEGIN
    INSERT INTO user_stats (user_id) VALUES (NEW.id);
END;
-- +goose StatementEnd

-- +goose Down
DROP TABLE user_stats;
DROP TABLE users;
