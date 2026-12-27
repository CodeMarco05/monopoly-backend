# monopoly-backend

Go server for a Monopoly-style board game with custom maps. It keeps the rules,
the game state and the players; the web app is a separate project.

- **Games:** public or password protected, join codes for share links, solo or
  with many players, saved after every move for replay and rejoin.
- **Maps:** seven presets and your own, in any shape, with crossings.
- **Rules:** auctions, building, prison, trading, loans with a discount for
  players who are behind, special dice, a robber and attacks, most of them
  adjustable per game.
- **Bots:** computer players with three personalities.
- **Frontend:** JSON over HTTP, live updates and a move log to animate.

Not built yet: bankruptcy and winning, selling houses, mortgages.

## Usage

Needs Go (the version in `go.mod`), [just](https://just.systems) and a
[Pocket ID](https://pocket-id.org) instance, see [Login](#login-pocket-id).

```sh
just        # list all recipes
just run    # start the server
go test ./...               # run the tests
just generate              # regenerate database/sqlc
just migration add_games   # create a new migration file
```

## Docker

```sh
docker compose up -d --build   # build the image and start the server
docker compose logs -f
docker compose down            # stop; the data stays in the "data" volume
```

`OIDC_ISSUER` and `OIDC_AUDIENCE` must be set, in `.env` or in your shell. The
server has to reach Pocket ID from inside the container, so `localhost` does not
work as the issuer. `PORT` is the port on your machine. The database and the log
file are in the volume, mounted at `/data`. `docker compose down -v` deletes it.

## GitHub workflows

- **Test** runs on every push: formatting, `go vet`, all tests, then the tests
  again with the race detector (`-short`, without the long game simulations).
- **Release image** is started by hand under Actions > Release image > Run
  workflow. Enter a version like `1.0.1` or `1.0.2-rc.2`; it pushes
  `ghcr.io/codemarco05/monopoly-backend` with that tag, and `latest` unless it
  is a release candidate.

## Configuration

Put your settings in a `.env` file in the project root (it is git-ignored).
`just` loads it; real environment variables take precedence.

| Variable        | Default                  |
| --------------- | ------------------------ |
| `PORT`          | `8080`                   |
| `HOST`          | all interfaces           |
| `DATA_DIR`      | `data`                   |
| `DATABASE_PATH` | `$DATA_DIR/monopoly.db`  |
| `OIDC_ISSUER`   | required                 |
| `OIDC_AUDIENCE` | required                 |
| `CORS_ORIGINS`  | none (`*` allows all)    |
| `BOT_DELAY`     | `1500ms`                 |
| `LOG_LEVEL`     | `info`                   |
| `LOG_FORMAT`    | `pretty`                 |
| `LOG_FILE`      | `$DATA_DIR/logs/server.log` |

Logs go to stdout and `LOG_FILE` (`off` disables the file), as `pretty` or
`json`. Every request is logged; `/health` only at `debug`. The file is not
rotated.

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
internal/bot/        computer players (optional, see its README)
internal/engine/     game state, phases, statuses and actions
internal/board/      maps: fields, connections, settings and validation
internal/loan/       loan calculation (terms are a placeholder)
internal/auth/       Pocket ID token checks
internal/live/       change signals for live updates
internal/logging/    logger setup
internal/repository/ data access
internal/domain/     core types
```

## Login (Pocket ID)

The API accepts access tokens. In Pocket ID, create a public client with PKCE
for the web app, then start the server with:

```sh
OIDC_ISSUER=https://id.example.com OIDC_AUDIENCE=<client id> just run
```

Both variables are required, in development too. The server does not start
without them or if Pocket ID is unreachable.

`OIDC_ISSUER` must equal Pocket ID's `APP_URL`. If you register this server
under Pocket ID's "APIs", use its resource URI as `OIDC_AUDIENCE` and send it as
`resource` when logging in. The web app must request the `openid profile`
scopes and send `Authorization: Bearer <access token>`. Set `CORS_ORIGINS`
(comma separated) for a web app on another origin.

## API

All endpoints, payloads and live updates are described in
[ENDPOINTS.md](ENDPOINTS.md). A test fails if it does not list exactly the
registered routes; keep the descriptions current when you change a handler.

## Maps

Seven preset maps (`internal/board/presets`) are stored at startup: Village,
Metropolis, Oasis, Canals, Honeycomb, Speedway and Islands.

A map's `settings` are the recommended preset. A game can override single
values when it is created.

A map is a graph of fields. Each field has a polygon `shape`, a `type` and
type-specific `props`. Connections are one way; a field with several is a
crossing, and each way needs a `direction` name.

To add a field type, register its props check in `internal/board/types.go` and
its effect in a rule module in `internal/engine` (see below).

## Adding rules and moves

Every rule is a `Module` in `internal/engine`, one per file. Write one and add
it to `Rules()`. A module can:

| Use                      | To                                              |
| ------------------------ | ----------------------------------------------- |
| `r.Action`               | add a move, with its choices for the client     |
| `r.Guard`                | forbid moves, including other modules' moves    |
| `On(r, ...)`             | react to an event or change its outcome         |
| `r.Factor`               | add a measure to the player ranking             |
| `Emit`                   | offer an event of its own to other modules      |
| `c.PushPhase`            | interrupt the turn, like an auction does        |
| `c.Load` / `c.Store`     | remember data in the game state                 |
| `Player.SetStatus`       | put a player in a condition, like prison        |
| `c.Rule`                 | stay off unless a map turns it on, with settings |

`extend_test.go` adds a house rule this way without changing the engine.

A new field type also needs a props check in `internal/board/types.go`.

Saved states never change, but running games use the current code for their
next move. Make new rules optional with `c.Rule` so running games keep theirs.
