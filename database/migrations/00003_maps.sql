-- +goose Up
CREATE TABLE maps (
    id         TEXT     PRIMARY KEY NOT NULL,
    owner_id   TEXT     NOT NULL REFERENCES users (id),
    name       TEXT     NOT NULL,
    public     BOOLEAN  NOT NULL DEFAULT FALSE,
    definition TEXT     NOT NULL CHECK (json_valid(definition)),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE games ADD COLUMN map_id TEXT REFERENCES maps (id) ON DELETE SET NULL;
-- Copy of the map definition, so editing a map never changes a game.
ALTER TABLE games ADD COLUMN board TEXT NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE games DROP COLUMN board;
ALTER TABLE games DROP COLUMN map_id;
DROP TABLE maps;
