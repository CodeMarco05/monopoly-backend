# Bots

Computer players. They see what a human sees and use the same moves; they
have no access to the dice.

| File          | Decides about                                   |
| ------------- | ----------------------------------------------- |
| `bot.go`      | the list of advisors and their order            |
| `profiles.go` | personalities (numbers only)                    |
| `think.go`    | what lots, fields and dice rolls are worth      |
| `property.go` | buying, auctions, building                      |
| `turn.go`     | rolling, prison, special dice, routes           |
| `money.go`    | loans                                           |
| `rivals.go`   | trades, robber, attacks                         |
| `runner.go`   | when bots move                                  |

**Change behaviour:** edit the numbers in `profiles.go`.
**Take a skill away:** remove its line from `advisors` in `bot.go`.
**Teach a new move:** write an advisor and add it to the list. Without one,
bots ignore the move.

**Remove bots completely:** delete `internal/bot` and `cmd/api/bots.go`, and
the `addBots` lines in `cmd/api/main.go`. Remove the bot endpoints from
`ENDPOINTS.md`. Running games with bots stop at a bot's turn, so delete them.
