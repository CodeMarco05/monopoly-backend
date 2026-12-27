-- +goose Up
CREATE TABLE games (
    id            TEXT     PRIMARY KEY NOT NULL,
    name          TEXT     NOT NULL,
    owner_id      TEXT     NOT NULL REFERENCES users (id),
    -- NULL means the game is public.
    password_hash TEXT,
    -- NULL means there is no player limit.
    max_players   INTEGER  CHECK (max_players >= 2),
    status        TEXT     NOT NULL DEFAULT 'waiting'
                  CHECK (status IN ('waiting', 'running', 'finished')),
    winner_id     TEXT     REFERENCES users (id),
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    started_at    DATETIME,
    finished_at   DATETIME
);

CREATE INDEX games_status ON games (status, created_at);

CREATE TABLE game_players (
    game_id   TEXT     NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    user_id   TEXT     NOT NULL REFERENCES users (id),
    seat      INTEGER  NOT NULL,
    joined_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (game_id, user_id),
    UNIQUE (game_id, seat)
);

CREATE INDEX game_players_user ON game_players (user_id);

-- Append only: one full snapshot per action. The highest version is the
-- current state, all versions in order are the replay.
CREATE TABLE game_states (
    game_id    TEXT     NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    version    INTEGER  NOT NULL CHECK (version >= 1),
    actor_id   TEXT     NOT NULL REFERENCES users (id),
    action     TEXT     NOT NULL,
    state      TEXT     NOT NULL CHECK (json_valid(state)),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (game_id, version)
);

-- +goose Down
DROP TABLE game_states;
DROP TABLE game_players;
DROP TABLE games;
