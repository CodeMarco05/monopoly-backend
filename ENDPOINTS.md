# API reference

For frontend developers. The base URL is `http://localhost:8080` in
development. Bodies are JSON, IDs are UUIDs and times are RFC 3339.

- [Basics](#basics)
- [General](#general)
- [Profile](#profile)
- [Maps](#maps)
- [Games](#games)
- [Bots](#bots)
- [Game state](#game-state)
- [Moves](#moves)
- [Crossings](#crossings)
- [Animations](#animations)
- [Special dice](#special-dice)
- [Robber](#robber)
- [Attack](#attack)
- [Ranking](#ranking)
- [Loans](#loans)
- [Trading](#trading)
- [Live updates](#live-updates)

## Basics

### Login

All environments, including development, log in through Pocket ID. There are no
test tokens.

Log in at Pocket ID with authorization code and PKCE, requesting
`openid profile`. Send the **access token** with every request (the ID token is
rejected):

```
Authorization: Bearer <access token>
```

If the server is registered under Pocket ID's "APIs", also send its resource URI
as `resource` when logging in. A user is created on their first request.

Only `GET /health` and `GET /loans/quote` work without a login.

### Errors

```json
{ "error": "game is full" }
```

| Status | Meaning                                                              |
| ------ | -------------------------------------------------------------------- |
| 400    | invalid body, value or move parameters                               |
| 401    | token missing, invalid or expired                                    |
| 403    | wrong password, or not allowed for you                               |
| 404    | not found, also for private maps of others                           |
| 409    | not possible now: game full, wrong status, outdated version, etc.    |
| 500    | server error                                                         |
| 502    | your profile could not be loaded from Pocket ID                      |

Unknown paths and methods get a plain text 404 or 405.

### CORS

The server must list your app's origin in `CORS_ORIGINS`, or `*` to allow all.

## General

### `GET /health`

No login. Returns `{"status":"ok"}`.

### `GET /loans/quote`

No login. Query: `amount` (1 to 1000000000) and `rounds` (1 to 100), for
example `/loans/quote?amount=1000&rounds=3`.

```json
{
  "amount": 1000, "rounds": 3,
  "interest_rate": 800, "discount_percent": 0,
  "interest": 80, "total": 1080,
  "payments": [360, 360, 360]
}
```

`interest_rate` is for the whole term in basis points (800 = 8 %).
The default terms (5 % plus 1 % per round) are a **placeholder** and will change.
Optional `base_percent` and `per_round_percent` (0 to 100) preview the terms of
a game. This one knows no player, so it has no ranking discount: in a game use
[`GET /games/{id}/loans/quote`](#get-gamesidloansquoteamount1000rounds3).

## Profile

### `GET /me`

```json
{
  "user": {
    "id": "…", "username": "ada", "display_name": "Ada L",
    "created_at": "…", "updated_at": "…"
  },
  "stats": {
    "user_id": "…", "games_played": 0, "games_won": 0, "games_lost": 0,
    "bankruptcies": 0, "properties_bought": 0,
    "rent_collected": 0, "rent_paid": 0,
    "games_started": 0, "dice_rolls": 0, "starts_passed": 0,
    "auctions_won": 0, "houses_built": 0, "taxes_paid": 0, "prison_visits": 0
  }
}
```

Stats are counted as moves happen and are kept when a game is deleted.
`rent_*` and `taxes_paid` are money, the others are counts. `properties_bought`
includes auctions won. `games_played`, `games_won`, `games_lost` and
`bankruptcies` stay 0 until games can be finished.

Every player in a [game state](#game-state) also has `stats` with the values of
that game (without the `games_*` ones; keys that are 0 may be missing).

## Maps

A map is a graph: **fields** are the spaces, **connections** are one-way paths
between them. A field with several outgoing connections is a crossing.

```json
{
  "name": "My map",
  "public": false,
  "definition": {
    "start": "go",
    "fields": [
      {
        "id": "go", "type": "plain", "name": "Start", "color": "#22aa55",
        "shape": [{ "x": 0, "y": 0 }, { "x": 10, "y": 0 }, { "x": 5, "y": 8 }]
      },
      {
        "id": "harbor", "type": "property", "name": "Harbor",
        "shape": [{ "x": 12, "y": 0 }, { "x": 22, "y": 0 }, { "x": 17, "y": 8 }],
        "props": { "price": 100, "rent": 10, "group": "blue",
                   "house_cost": 50, "house_rents": [40, 120] }
      }
    ],
    "connections": [
      { "from": "go", "to": "harbor" },
      { "from": "harbor", "to": "go" }
    ],
    "settings": { "start_cash": 1500 }
  }
}
```

Each field may have a `model`: a reference to its 3D model, such as the URL of a
glTF file (up to 2000 characters). The server stores it and does not host files.

`shape` is a polygon with 3 to 200 points in your own coordinates, so a field
can have any form. `direction` on a connection is required, and unique per
field, at crossings.

### Preset maps

Seven maps come with the server. They are public, appear in `GET /maps` with the
owner `00000000-0000-0000-0000-000000000000`, and cannot be changed or deleted.
To customise one, load it and save it as a new map with `POST /maps`.

| `id`                                   | Name               | Fields | Notes                               |
| -------------------------------------- | ------------------ | ------ | ----------------------------------- |
| `00000000-0000-4000-8000-000000000001` | Village (small)    | 16     | one die, start cash 800, quick      |
| `00000000-0000-4000-8000-000000000002` | Metropolis (large) | 40     | default settings                    |
| `00000000-0000-4000-8000-000000000003` | Oasis (crossings)  | 33     | two roads through the middle, three crossings |
| `00000000-0000-4000-8000-000000000004` | Canals (figure eight) | 31     | two loops sharing one crossing, start cash 1200 |
| `00000000-0000-4000-8000-000000000005` | Honeycomb (hexagons) | 31     | six-cornered fields, a road through the middle |
| `00000000-0000-4000-8000-000000000006` | Speedway (pit lane) | 41     | long track with a shortcut, start bonus 300 |
| `00000000-0000-4000-8000-000000000007` | Islands (bridges)  | 36     | three islands, one crossing on each |

`y` points down. Fields are 10 × 10 squares, except on Honeycomb, where they
have six corners. Draw each field from its `shape`.

### Field types

| `type`         | `props`                                                                 |
| -------------- | ----------------------------------------------------------------------- |
| `plain`        | none                                                                    |
| `property`     | `price` (> 0), `rent` (≥ 0); optional `group`, `house_cost`, `house_rents` |
| `tax`          | `amount` (> 0)                                                          |
| `prison`       | none                                                                    |
| `go_to_prison` | none; the map then needs a `prison` field                               |

`house_rents` is the rent with 1, 2, … houses; its length is the maximum number
of houses. It requires `house_cost`.

### Settings

Omitted keys use the default.

| Key                      | Default | Meaning                                       |
| ------------------------ | ------- | --------------------------------------------- |
| `start_cash`             | 1500    | cash at the start                             |
| `start_bonus`            | 200     | paid for passing or reaching the start        |
| `double_bonus_on_start`  | false   | ending a move on the start pays twice         |
| `dice_count`             | 2       | 1 to 10                                       |
| `dice_sides`             | 6       | 2 to 100                                      |
| `doubles_roll_again`     | false   | equal dice give another roll (2 or more dice) |
| `auto_routes`            | true    | [crossings](#crossings) decide by themselves  |
| `route_change_percent`   | 10      | share of your cash for another direction      |
| `rent_percent`           | 100     | scales all rents, 0 to 1000                   |
| `double_rent_full_group` | false   | a whole group doubles rent without houses     |
| `auctions_enabled`       | true    | unbought properties are auctioned, else `skip` |
| `building_enabled`       | true    | players can build houses                      |
| `build_without_group`    | false   | houses without owning the whole group         |
| `even_building`          | false   | build evenly across the lots of a group       |
| `bail_allowed`           | true    | players may pay to leave prison               |
| `bail`                   | 50      | price of that                                 |
| `prison_turns`           | 3       | own turns spent in prison (at least 1)        |
| `prison_rent`            | true    | owners in prison still receive rent           |
| `loans_enabled`          | true    | players can take [loans](#loans)              |
| `loan_max_debt`          | 0       | most a player may owe, 0 for no limit         |
| `loan_base_percent`      | 5       | interest of every loan                        |
| `loan_round_percent`     | 1       | added interest per round                      |
| `loan_rank_discount_percent` | 50  | interest taken off for the last in the [ranking](#ranking) |
| `lucky_dice_enabled`     | false   | [special dice](#special-dice) for high rolls  |
| `lucky_dice_price`       | 100     | price for one turn                            |
| `lucky_dice_rolls`       | 2       | strength, 2 to 10                             |
| `lucky_dice_cooldown`    | 3       | own turns to wait before buying again         |
| `cheat_dice_enabled`     | false   | special dice that avoid costly fields         |
| `cheat_dice_price`       | 150     | price for one turn                            |
| `cheat_dice_rolls`       | 2       | strength, 2 to 10                             |
| `cheat_dice_cooldown`    | 3       | own turns to wait before buying again         |
| `robber_enabled`         | false   | players can buy a [robber](#robber)           |
| `robber_price`           | 200     | price per attempt                             |
| `robber_success_percent` | 30      | chance of success, 0 to 100                   |
| `attack_enabled`         | false   | players can call an [attack](#attack)         |
| `attack_price`           | 250     | price per attack                              |
| `attack_damage_percent`  | 50      | taken off price and rent, 1 to 100            |
| `attack_radius`          | 1       | fields around the target, 0 to 20             |
| `attack_turns`           | 10      | duration in turns, 0 for the whole game       |
| `rules`                  | none    | optional rules by name; none are built in     |

### Playable maps

Private maps can be saved unfinished; `problems` then lists what is missing.
Public maps and maps used for a game must have no problems: the start exists,
every field has a way out and is reachable from the start, and all fields are
valid. Limits: 1000 fields, 4000 connections, 8 MiB per request.

### `GET /maps/field-types`

```json
{ "field_types": ["go_to_prison", "plain", "prison", "property", "tax"],
  "default_settings": { "start_cash": 1500, "…": "…" } }
```

### `GET /maps`

Public maps and your own, without definitions.

```json
[{ "id": "…", "owner_id": "…", "name": "My map", "public": false, "updated_at": "…" }]
```

### `POST /maps`

Body: `{name, public, definition}` as above. Returns **201** with the map:

```json
{ "id": "…", "owner_id": "…", "name": "My map", "public": false,
  "definition": { "…": "…" }, "problems": [], "updated_at": "…" }
```

In an unfinished map, `definition.fields` and `definition.connections` can be
`null`.

### `GET /maps/{id}`

A public map or your own, in the same form.

### `PUT /maps/{id}`

Replaces your map. Same body as `POST /maps`, returns the map. Existing games
keep their copy.

### `DELETE /maps/{id}`

Deletes your map. Returns **204**. Existing games keep their copy.

## Games

A game is `waiting`, then `running`, then `finished`.

```json
{
  "id": "…", "name": "Friday", "owner_id": "…",
  "private": true,
  "max_players": 4,
  "status": "waiting",
  "created_at": "…",
  "map_id": "…",
  "winner_id": null
}
```

`max_players` 0 means no limit. `map_id` is `null` if the map was deleted.
Nothing finishes a game yet, because bankruptcy and winning are not built.

### `GET /games`

All waiting games, public and private.

### `GET /games/mine`

All games you are in, any status.

### `GET /games/settings`

Everything that can be set for a new game, to build the form from. With
`?map_id=…` the defaults are the preset of that map. Send only changed values in
`settings` of `POST /games`.

```json
{ "settings": [
  { "key": "start_cash", "type": "integer", "group": "money",
    "label": "Starting cash", "description": "Money of every player at the start",
    "default": 1500, "min": 0, "max": 1000000000 },
  { "key": "auctions_enabled", "type": "boolean", "group": "property",
    "label": "Auctions", "description": "A property that is not bought goes to auction",
    "default": true }
] }
```

Groups are `money`, `dice`, `movement`, `property`, `building`, `prison`, `loans` and `special`.

### `POST /games`

```json
{ "name": "Friday", "map_id": "…", "password": "secret",
  "max_players": 4, "settings": { "start_cash": 2000 } }
```

Only `name` and `map_id` are required. A `password` (up to 72 bytes) makes the
game private. `max_players` is 0 or at least 2. `settings` overrides single
values of the map; unknown keys are rejected. You become the owner and first player. Returns **201** with
the game.

### `GET /games/{id}`

The game plus its players in turn order. Private games: players only.

```json
{ "…": "game fields",
  "players": [{ "id": "…", "username": "ada", "display_name": "Ada L", "seat": 1 }],
  "join_code": "K7QMX2AB" }
```

`join_code` is only there if you are a player. See [Sharing](#sharing).

### `DELETE /games/{id}`

Owner only, in any status. Deletes the game with its states, so it cannot be
rejoined or replayed by anyone. Player stats are kept. Returns **204**.

### `POST /games/{id}/join`

Body for private games: `{"password": "secret"}`. Returns **204**. Joining
again is fine and needs no password. New players can only join while the game is
waiting.

### Sharing

Every game has an 8 character `join_code`. Whoever has it can join **without the
password**, so it works for private games. Build the share link in your app, for
example `https://your-app/join/K7QMX2AB`; the user logs in, then you call the
endpoints below. Codes are not case sensitive, and spaces and dashes are
ignored.

### `GET /join/{code}`

What is behind a code, to show before joining: the game fields plus
`player_count`. 404 for an unknown code.

### `POST /join/{code}`

Joins the game. Returns **200** with the game like `GET /games/{id}`. The player
limit still applies, and new players cannot join after the start (409). Players
who are already in can use it to get back.

### `POST /games/{id}/code`

Owner only. Replaces the code, so old links stop working. Returns
`{"join_code": "…"}`.

### `POST /games/{id}/start`

Owner only. No body. Returns **204**. The owner can start alone; nobody can join
after the start.

### `GET /games/{id}/board`

The map this game is played on (the `definition` object, including overridden
settings). Draw the board from this, not from `/maps`. Private games: players
only.

### `GET /games/{id}/fields/{field}`

The current values of one field, with all rules applied, for a detail view.
Private games: players only.

```json
{
  "id": "harbor", "type": "property", "name": "Harbor", "color": "#4fc3f7",
  "model": "https://…/harbor.glb",
  "visitors": ["<player id>"],
  "property": {
    "group": "blue", "owner_id": null,
    "base_price": 100, "price": 100, "rent": 10,
    "houses": 0, "house_cost": 50, "house_rents": [40, 120],
    "damage": null
  }
}
```

`property` exists only for properties, `tax` (the amount) only for tax fields.
`model` is missing if the map sets none.

### `GET /games/{id}/loans/quote?amount=1000&rounds=3`

Players of a running game. What this loan would cost **you** right now, with the
ranking discount applied. Same response as [`GET /loans/quote`](#get-loansquote).
409 if loans are off.

### `GET /games/{id}/state`

Players only, after the start. Returns the latest [state](#game-state).

### `GET /games/{id}/options`

Players of a running game. What **you** can do now:

```json
{ "version": 3, "options": [ { "name": "bid", "choices": { "min": 101, "max": 1500 } },
                             { "name": "pass" } ] }
```

Outside your turn the list has only trading and loan moves (or is empty).

### `POST /games/{id}/actions`

```json
{ "base_version": 3, "action": "bid", "params": { "amount": 150 } }
```

`base_version` is the version your options belong to. If the game has moved on,
you get **409**: reload and decide again. Returns the new state.

### `GET /games/{id}/replay`

All states, oldest first, and an empty list before the start. Public games:
everyone. Private games: players only.

### `GET /games/{id}/ranking`

Why the players ranked as they did, after every move. Visible like the replay,
and much smaller, so use it for charts and end-of-game screens. See
[Ranking](#ranking).

```json
{ "factors": [{ "name": "cash", "weight": 2 }, { "name": "debt", "weight": -2 }],
  "history": [
    { "version": 2, "turn": 1,
      "standings": [{ "player": "…", "rank": 1, "score": 63, "form": "ahead",
                      "values": { "cash": 900, "debt": 540 },
                      "points": { "cash": 33.3, "debt": -12 } }],
      "stats": { "<player id>": { "dice_rolls": 1 } } }
  ] }
```

`factors` are the categories with their weights in this game (the example is
shortened). `stats` counts what each player did up to that move.

### `GET /games/{id}/events`

See [Live updates](#live-updates).

## Bots

Computer players with one of three personalities. They move on their own, one
move about every 1.5 seconds (`BOT_DELAY` on the server), so you can animate
each. In the game they are normal players; `display_name` is the bot's name and
`username` is `bot`. A game needs at least one human, its owner.

### `GET /bots`

```json
[{ "key": "cautious", "name": "Carla Careful", "description": "…" },
 { "key": "balanced", "name": "Ben Balanced", "description": "…" },
 { "key": "aggressive", "name": "Axel Allin", "description": "…" }]
```

### `POST /games/{id}/bots`

Owner only, before the start. Body: `{"personality": "balanced"}`. Returns
**201** with `{"id": "…"}`. Up to 8 bots of each personality; the player limit
applies.

### `DELETE /games/{id}/bots/{bot}`

Owner only, before the start. Returns **204**.

## Game state

```json
{
  "version": 2,
  "actor_id": "…",
  "action": "roll",
  "created_at": "…",
  "state": {
    "turn": 1,
    "current": 0,
    "rolled": true,
    "log": [
      { "type": "rolled", "player": "…", "dice": [3, 4] },
      { "type": "moved", "player": "…", "from": "go", "to": "harbor" }
    ],
    "last_roll": [3, 4],
    "standings": [
      { "player": "…", "rank": 1, "score": 100, "form": "even",
        "values": { "cash": 1500, "debt": 0 } }
    ],
    "players": [
      { "id": "…", "cash": 1500, "position": "harbor", "lots": [], "statuses": [],
        "stats": { "dice_rolls": 1 }, "cooldowns": {} }
    ],
    "phases": [
      { "name": "turn" },
      { "name": "offer", "data": { "lot": "harbor", "price": 100 } }
    ],
    "data": { "houses": { "harbor": 1 } }
  }
}
```

- `current` is the index in `players` of whose turn it is.
- `position` and `lots` are field IDs.
- `cooldowns` says what a player cannot use yet, see
  [special dice](#cooldown).
- `standings` is the [ranking](#ranking), best player first (shortened above).
- The **last** entry of `phases` is the active one.
- `data` holds values of single rules. A key appears once its rule was used:
  `houses` (count per field), [`loans`](#loans), [`trades`](#trading),
  [`damage`](#attack) and [`robbery`](#robber). Ignore other keys.

| Phase     | `data`                                                        |
| --------- | ------------------------------------------------------------- |
| `turn`    | none                                                          |
| `move`    | `{steps_left, ways: [{from, to, direction}]}` (at a crossing) |
| `offer`   | `{lot, price}` (unowned property)                             |
| `auction` | `{lot, high_bid, high_bidder, passed: [ids]}`                 |

`high_bidder` is all zeros before the first bid.

| Status   | `data`                                |
| -------- | ------------------------------------- |
| `prison` | `{reason, turns_left}`                |
| `special_dice` | `{kind}`: `lucky` or `cheat`  |

A status looks like `{"name": "prison", "since_turn": 4, "data": {…}}`.

## Moves

Build your buttons from `/options`; new rules can add moves.

| `action`           | `params`              | `choices` in options              | When                                  |
| ------------------ | --------------------- | --------------------------------- | ------------------------------------- |
| `roll`             | none                  | none                              | your turn, not yet rolled (or rolled doubles), not in prison |
| `end_turn`         | none                  | none                              | your turn, after rolling, or in prison |
| `choose_direction` | `{"direction": "…"}`  | list of `{from, to, direction}`   | at a crossing, `auto_routes` off      |
| `set_route`        | `{"field": "fork", "direction": "south"}` | list of `{field, route, ways, cost_percent}` | your turn, before rolling |
| `clear_route`      | `{"field": "fork"}`   | list of field IDs                 | your turn, before rolling             |
| `buy`              | none                  | none                              | offered a property you can afford     |
| `start_auction`    | none                  | none                              | offered a property, auctions on       |
| `skip`             | none                  | none                              | offered a property, auctions off      |
| `bid`              | `{"amount": 150}`     | `{min, max}`                      | in an auction                         |
| `pass`             | none                  | none                              | in an auction                         |
| `build`            | `{"lot": "harbor"}`   | list of field IDs                 | your turn, adds one house             |
| `pay_bail`         | none                  | none                              | your turn, in prison, if the map allows bail and you can afford it |
| `buy_lucky_dice`   | none                  | `{price}`                         | your turn, before rolling, if enabled |
| `buy_cheat_dice`   | none                  | `{price}`                         | your turn, before rolling, if enabled |
| `buy_attack`       | `{"lot": "harbor"}`   | `{price, percent, radius, turns, lots}` | your turn, once, if enabled |
| `buy_robber`       | none                  | `{price, success_percent}`        | your turn, once, if others own property |
| `take_loan`        | `{"amount": 500, "rounds": 10}` | `{base_percent, per_round_percent, discount_percent, max_rounds, max_total}` | any time, if loans are on |
| `repay_loan`       | `{"id": 1}`           | list of loans you can pay off     | any time                              |
| `propose_trade`    | see [Trading](#trading) | `{cash, lots, partners}`        | any time, up to 5 open offers         |
| `accept_trade`     | `{"id": 1}`           | list of offers you can accept     | any time                              |
| `reject_trade`     | `{"id": 1}`           | list of offers to you             | any time                              |
| `cancel_trade`     | `{"id": 1}`           | list of your offers               | any time                              |

Rent, tax, the start bonus and going to prison happen automatically. Cash can
currently become negative.

## Crossings

With `auto_routes` (the default) a move never stops at a crossing. Every player
has their own rotation per crossing: the first time they pass they take the first
way, then the second, and so on, in the order of the map's `connections`.

To go another way, call `set_route` on your turn **before rolling**. Nothing is
charged yet. When you next pass that crossing you take your direction and pay
`route_change_percent` of the cash you have at that moment. This does not move
the rotation on. Until then you can `clear_route`. If you pick the direction that
comes next anyway, it stays free.

The routes are in the state under `data.routes`, by player ID and field ID:

```json
{ "<player id>": { "fork": { "next": "south", "override": "east" } } }
```

A crossing without an entry goes the first way next.

With `auto_routes` off, the move pauses in the `move` phase and the player uses
`choose_direction` for free.

## Animations

`log` in a state lists everything that happened in **that move**, in order. Play
the entries one after another, then show the rest of the state. It is the same
in the action response, the live stream and replays. It is empty for the first
state. Ignore types you do not know, as new rules add new ones.

Every entry has `type` and `player`; `amount` is money and `lot`, `from`, `to`
are field IDs.

| `type`             | `player` is     | Other fields               | Note                                   |
| ------------------ | --------------- | -------------------------- | -------------------------------------- |
| `rolled`           | roller          | `dice`, `kind`             | `kind` only with special dice          |
| `moved`            | walker          | `from`, `to`               | one entry per field                    |
| `salary`           | receiver        | `amount`                   | start bonus                            |
| `paid_rent`        | payer           | `other` (owner), `lot`, `amount` |                                  |
| `paid_tax`         | payer           | `lot`, `amount`            |                                        |
| `sent_to_prison`   | prisoner        | `from`, `to`               | a jump, not a walk                     |
| `left_prison`      | prisoner        | `kind`, `amount`           | `kind`: `bail` or `served`             |
| `bought`           | buyer           | `lot`, `amount`            |                                        |
| `skipped`          | player          | `lot`                      | not bought, no auction                 |
| `auction_started`  | current player  | `lot`                      |                                        |
| `bid`              | bidder          | `lot`, `amount`            |                                        |
| `passed`           | bidder          | `lot`                      |                                        |
| `auction_won`      | winner          | `lot`, `amount`            |                                        |
| `auction_unsold`   | current player  | `lot`                      | nobody bid                             |
| `built`            | builder         | `lot`, `amount`            | one house                              |
| `bought_dice`      | buyer           | `kind`, `amount`           |                                        |
| `robber_hired`     | thief           | `amount`                   | followed by one of the next three      |
| `robbery_failed`   | thief           |                            |                                        |
| `lot_stolen`       | thief           | `other` (victim), `lot`    |                                        |
| `house_destroyed`  | thief           | `other` (victim), `lot`    |                                        |
| `trade_proposed`   | proposer        | `other`, `trade`           | `trade` as in [Trading](#trading)      |
| `trade_accepted`   | who accepted    | `other`, `trade`           |                                        |
| `trade_rejected`   | who rejected    | `other`, `trade`           |                                        |
| `trade_cancelled`  | who cancelled   | `other`, `trade`           |                                        |
| `turn_started`     | next player     |                            |                                        |
| `attack`           | attacker        | `lot` (target), `lots` (hit), `percent`, `amount` |                 |
| `value_restored`   | whose turn ended | `lots`                    | damage is over                         |
| `loan_taken`       | borrower        | `amount`, `percent`        | `percent` is the ranking discount      |
| `loan_payment`     | borrower        | `amount`                   | automatic, at the end of their turn    |
| `loan_repaid`      | borrower        | `amount`                   | paid off early                         |
| `route_taken`      | walker          | `from`, `to`, `kind`, `amount` | at a crossing; `kind`: `auto` or `paid` |

## Special dice

If a map or game enables them, a player can buy one kind per turn, before
rolling. They last until the end of that turn, including extra rolls after
doubles. The server rolls several times (`*_dice_rolls`) and keeps one result:

- **lucky:** the highest.
- **cheat:** the one with the smallest share of costly fields: rent, tax or going
  to prison. At a crossing all ways count. It improves the odds but guarantees
  nothing.

Other players see the `special_dice` status.

### Cooldown

After buying, the same kind is blocked for the rest of the turn and for your next
`lucky_dice_cooldown` or `cheat_dice_cooldown` turns (default 3, 0 = no wait).
Each kind counts separately, and only your own turns count.

Every player in the state has `cooldowns`:

```json
{ "cooldowns": { "lucky_dice": 4 } }
```

The number is how many of that player's turns still have to **end** before they
can buy again. With a cooldown of 3 it is 4 right after buying, 3 at the start of
the next turn, and the key disappears when the wait is over. While it is there,
`buy_lucky_dice` is not in the options. Use it to grey out the button and show the
count. The full length is in the settings of `GET /games/{id}/board`.

## Robber

If enabled, a player can buy a robber once per turn. The price is paid whether
or not the robber succeeds. On success the robber takes a **random** property of
another player, with its houses, or destroys one house on a random property.
With houses on the board, both are equally likely.

The result of the latest robber is in the state under `data.robbery`:

```json
{ "turn": 7, "thief": "…", "outcome": "stole_lot", "victim": "…", "lot": "harbor" }
```

`outcome` is `stole_lot`, `destroyed_house` or `failed`; after a failure
`victim` is all zeros and `lot` is empty. For the animation use the [log](#animations).

## Attack

If enabled, a player can call an attack on a property once per turn. It and all
properties within `attack_radius` connections, in either direction, lose
`attack_damage_percent` of their **price and rent** for `attack_turns` turns,
counting the current one. This can hit your own properties too. A new attack
replaces older damage on a field instead of adding to it.

Damaged fields are in the state under `data.damage`, so you can mark them:

```json
{ "harbor": { "percent": 50, "until_turn": 16 } }
```

`until_turn` 0 means for the whole game.

## Ranking

Every state has `standings`, best player first. Use the states of the replay to
draw how the game went.

```json
[{ "player": "…", "rank": 1, "score": 82, "form": "ahead",
   "values": { "cash": 900, "property_value": 420, "rent_power": 60,
               "buildings": 100, "debt": 0 },
   "points": { "cash": 28.6, "property_value": 28.6, "rent_power": 17.1,
               "buildings": 7.7, "debt": 0 } }]
```

- `score` is 0 to 100. Each value is compared with the player who has the most of
  it, then weighted: cash 2, property value 2, rent power 2, buildings 1,
  debt −2.
- `form` is `ahead`, `even` or `behind`: more than 10 points above or below the
  average.
- `values` are the amounts per category, `points` what each added to or took from
  the score. A category nobody has anything of has no points and does not count.
  Because of rounding, and as the score stays within 0 to 100, the points may not
  add up exactly.
- Players with the same score share a `rank`.
- New rules may add `values`.

A map or game can change the weights (0 ignores a value):

```json
{ "rules": { "ranking": { "cash": 1, "debt": 0 } } }
```

## Loans

A player can borrow from the bank at any time, also outside their turn and during
an auction, as often as they like (up to 20 open loans). `rounds` is 1 to 100.
The interest for the whole term is `base + per_round × rounds` percent, less the
[ranking](#ranking) discount, rounded up. The leader gets no discount, the last
player the full `loan_rank_discount_percent`, others in proportion to their
score. It is fixed when the loan is taken. One instalment is taken automatically at the end of each of the borrower's
turns, the first one at the end of the current turn if it is theirs.

`repay_loan` pays off everything that is left, **without** a discount on the
interest. Cash can become negative from instalments; this does not block new
loans. `max_total` is the debt still allowed, or `null` without a limit.

Open loans are in the state under `data.loans`:

```json
{ "last_id": 1,
  "open": [{ "id": 1, "player": "…", "amount": 1000, "discount_percent": 0,
             "payments": [360, 360, 360] }] }
```

## Trading

Players exchange money and properties at any time, also outside their turn and
during an auction. `give` goes from you to the other player, `take` comes back.
Either side can be left out, so gifts are possible.

```json
{ "base_version": 7, "action": "propose_trade",
  "params": { "to": "<player id>",
              "give": { "money": 100, "lots": ["harbor"] },
              "take": { "lots": ["mill"] } } }
```

The choices of `propose_trade` are what you and the others have:

```json
{ "cash": 900, "lots": ["harbor"],
  "partners": [{ "id": "…", "cash": 1200, "lots": ["mill"] }] }
```

Open offers are in the state under `data.trades`, visible to every player:

```json
{ "last_id": 1,
  "open": [{ "id": 1, "from": "…", "to": "…",
             "give": { "money": 100, "lots": ["harbor"] },
             "take": { "money": 0, "lots": ["mill"] } }] }
```

- Houses move with their property.
- Money that is bid in a running auction cannot be traded.
- Offers about a property that has changed hands are removed.
- Every trade move raises the state version, so others may get a 409 and have to
  reload.

## Live updates

`GET /games/{id}/events` is a server-sent event stream.

| Event     | Data                                   | Sent                                  |
| --------- | -------------------------------------- | ------------------------------------- |
| `game`    | like `GET /games/{id}`                 | on connect and when it changes        |
| `state`   | a state; the event ID is its `version` | the latest on connect, then every new one |
| `options` | like `GET /games/{id}/options`         | after new states, to players only     |
| `deleted` | `{}`                                   | the game was deleted; do not reconnect |

Lines starting with `:` are keep-alives.

The browser's `EventSource` cannot send the `Authorization` header. Use `fetch`,
for example with `@microsoft/fetch-event-source`:

```js
await fetchEventSource(`${api}/games/${id}/events`, {
  headers: { Authorization: `Bearer ${token}` },
  onmessage(msg) {
    if (msg.event === 'state') render(JSON.parse(msg.data));
  },
});
```

The stream ends when the token expires or the server restarts. Reconnect with a
fresh token and the header `Last-Event-ID: <last version>` to get the states you
missed.
