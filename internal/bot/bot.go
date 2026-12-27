// Package bot plays games on behalf of computer players. It is an add-on:
// nothing in the rest of the server depends on it. See README.md.
package bot

import (
	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

// View is what a bot knows when it decides: the same a human player sees.
type View struct {
	Board   board.Map
	State   engine.State
	Me      uuid.UUID
	Options []engine.Option
	Memory  *Memory
}

// Memory is what a bot remembers about one game.
type Memory struct {
	// Asked is the turn in which the bot last offered to buy a lot.
	Asked map[string]int
}

// Move is what a bot wants to do.
type Move struct {
	Action string
	Params any
}

// advisors are asked in this order, and the first with an idea wins. Each
// one handles one topic. Remove a line to take that skill away from bots.
var advisors = []func(*brain) (Move, bool){
	answerTrades,
	bidInAuction,
	decideOffer,
	chooseDirection,
	coverDebt,
	repayLoans,
	leavePrison,
	attackRival,
	hireRobber,
	offerTrade,
	build,
	planRoute,
	buyDice,
	carryOn,
}

// Decide returns the bot's next move. ok is false if it wants to wait.
func Decide(p Profile, v View) (move Move, ok bool) {
	if len(v.Options) == 0 {
		return Move{}, false
	}
	b := newBrain(p, v)
	if b.me == nil {
		return Move{}, false
	}
	for _, advise := range advisors {
		if move, ok := advise(b); ok {
			return move, true
		}
	}
	return Move{}, false
}
