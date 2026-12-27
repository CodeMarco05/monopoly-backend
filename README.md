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
internal/board/      maps: fields, connections, settings and validation
internal/loan/       loan calculation
internal/repository/ data access
internal/domain/     core types
```

## Endpoints

| Endpoint                                  | Description                    |
| ----------------------------------------- | ------------------------------ |
| `GET /health`                             | server is up                   |
| `GET /loans/quote?amount=500&rounds=10`   | cost and payments of a loan    |

The loan terms are a placeholder (`internal/loan`).

## Maps

A map's `settings` are the recommended preset. A game can override single
values when it is created.

A map is a graph of fields. Each field has a polygon `shape`, a `type` and
type-specific `props`. Connections are one way; a field with several is a
crossing, and each way needs a `direction` name.

To add a field type, register its props check in `internal/board/types.go` and
its effect in `internal/engine/field.go`.

## Adding rules and moves

Every rule is a `Module` in `internal/engine`, one per file. Write one and add
it to `Rules()`. A module can:

| Use                      | To                                              |
| ------------------------ | ----------------------------------------------- |
| `r.Action`               | add a move, with its choices for the client     |
| `r.Guard`                | forbid moves, including other modules' moves    |
| `On(r, ...)`             | react to an event or change its outcome         |
| `Emit`                   | offer an event of its own to other modules      |
| `c.PushPhase`            | interrupt the turn, like an auction does        |
| `c.Load` / `c.Store`     | remember data in the game state                 |
| `Player.SetStatus`       | put a player in a condition, like prison        |
| `c.Rule`                 | stay off unless a map turns it on, with settings |

`extend_test.go` adds a house rule this way without changing the engine.

A new field type also needs a props check in `internal/board/types.go`.

Saved states never change, but running games use the current code for their
next move. Make new rules optional with `c.Rule` so running games keep theirs.
