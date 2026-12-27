# monopoly-backend

## Usage

```sh
just        # list all recipes
just run    # start the server
just generate              # regenerate database/sqlc
just migration add_games   # create a new migration file
```

## Configuration

| Variable        | Default                  |
| --------------- | ------------------------ |
| `ADDR`          | `:8080`                  |
| `DATA_DIR`      | `data`                   |
| `DATABASE_PATH` | `$DATA_DIR/monopoly.db`  |

Migrations are applied automatically on startup.

## Layout

```
cmd/api/             entry point, startup and shutdown
database/            SQLite setup
database/migrations/ goose migrations (the schema)
database/queries/    SQL queries for sqlc
database/sqlc/       generated code, do not edit
internal/config/     settings from the environment
internal/server/     HTTP server and routes
internal/handler/    HTTP handlers
internal/service/    business logic
internal/engine/     game state, phases, statuses and actions
internal/repository/ data access
internal/domain/     core types
```

## Adding a game option

Define an `Action` in `internal/engine` (name, phase, `Available`, `Apply`)
and include it in `Rules()`. New phases and player statuses carry their meta
information in `Data`; see `auction.go` and `prison.go`.
