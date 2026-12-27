package bot

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

func decodeInto(raw json.RawMessage, v any) bool { return json.Unmarshal(raw, v) == nil }

// carryOn keeps the game moving when there is nothing clever to do.
func carryOn(b *brain) (Move, bool) {
	for _, action := range []string{"roll", "end_turn", "pass", "skip", "start_auction"} {
		if b.can(action) {
			return Move{Action: action}, true
		}
	}
	return Move{}, false
}

// leavePrison pays while there is still land to grab. Later, prison is a
// safe place to sit and collect rent.
func leavePrison(b *brain) (Move, bool) {
	if !b.can("pay_bail") {
		return Move{}, false
	}
	free, total := 0, 0
	for _, f := range b.Board.Fields {
		if f.Type == board.TypeProperty {
			total++
			if b.State.Owner(f.ID) == nil {
				free++
			}
		}
	}
	worthLeaving := free*3 > total || !b.Board.Settings.PrisonRent
	return Move{Action: "pay_bail"}, worthLeaving && b.affords(b.Board.Settings.Bail, b.reserve())
}

// buyDice buys special dice when they improve the expected roll by more
// than they cost.
func buyDice(b *brain) (Move, bool) {
	if !b.can("buy_lucky_dice") && !b.can("buy_cheat_dice") {
		return Move{}, false
	}
	odds := b.diceOdds()
	values := b.walkValues(b.me.Position, len(odds)-1)
	var sums []int
	normal := 0.0
	for sum, p := range odds {
		if p > 0 {
			sums = append(sums, sum)
			normal += p * values[sum]
		}
	}
	// bestOf is the expected value if the first total in this order, out of
	// several rolls, counts.
	bestOf := func(rolls int, order []int) float64 {
		expected, before, left := 0.0, 0.0, 1.0
		for _, sum := range order {
			before += odds[sum]
			rest := 1.0
			for range rolls {
				rest *= max(1-before, 0)
			}
			expected += (left - rest) * values[sum]
			left = rest
		}
		return expected
	}

	s := b.Board.Settings
	if b.can("buy_cheat_dice") && b.affords(s.CheatDicePrice, b.reserve()) {
		safest := slices.Clone(sums)
		slices.SortStableFunc(safest, func(x, y int) int { return cmp.Compare(values[y], values[x]) })
		if bestOf(s.CheatDiceRolls, safest)-normal > float64(s.CheatDicePrice) {
			return Move{Action: "buy_cheat_dice"}, true
		}
	}
	if b.can("buy_lucky_dice") && b.affords(s.LuckyDicePrice, b.reserve()) {
		highest := slices.Clone(sums)
		slices.Reverse(highest)
		if bestOf(s.LuckyDiceRolls, highest)-normal > float64(s.LuckyDicePrice) {
			return Move{Action: "buy_lucky_dice"}, true
		}
	}
	return Move{}, false
}

// wayValue is the average worth of the next fields along one way.
func (b *brain) wayValue(to string) float64 {
	s := b.Board.Settings
	ahead := max(s.DiceCount*(s.DiceSides+1)/2, 1)
	values := b.walkValues(to, ahead-1)
	total := b.landing(to)
	for _, v := range values[1:] {
		total += v
	}
	return total / float64(ahead)
}

// planRoute pays for another way if the automatic one is much worse.
func planRoute(b *brain) (Move, bool) {
	choices, ok := b.option("set_route")
	if !ok {
		return Move{}, false
	}
	s := b.Board.Settings
	for _, c := range choices.([]engine.RouteChoice) {
		if c.Route.Override != "" || !b.within(c.Field, s.DiceCount*s.DiceSides) {
			continue
		}
		var next, best float64
		direction := ""
		for _, way := range c.Ways {
			v := b.wayValue(way.To)
			if way.Direction == c.Route.Next {
				next = v
			}
			if direction == "" || v > best {
				best, direction = v, way.Direction
			}
		}
		fee := b.me.Cash * c.CostPercent / 100
		if direction != c.Route.Next && best-next > float64(fee)*1.2 && b.affords(fee, b.reserve()) {
			return Move{Action: "set_route", Params: map[string]string{"field": c.Field, "direction": direction}}, true
		}
	}
	return Move{}, false
}

// within reports whether a field is at most n steps ahead of the bot.
func (b *brain) within(field string, n int) bool {
	at := map[string]bool{b.me.Position: true}
	for range n + 1 {
		if at[field] {
			return true
		}
		next := map[string]bool{}
		for id := range at {
			for _, way := range b.Board.Next(id) {
				next[way.To] = true
			}
		}
		at = next
	}
	return false
}

// chooseDirection is used on maps without automatic routes.
func chooseDirection(b *brain) (Move, bool) {
	choices, ok := b.option("choose_direction")
	if !ok {
		return Move{}, false
	}
	ways := choices.([]board.Connection)
	best := slices.MaxFunc(ways, func(x, y board.Connection) int { return cmp.Compare(b.wayValue(x.To), b.wayValue(y.To)) })
	return Move{Action: "choose_direction", Params: map[string]string{"direction": best.Direction}}, true
}
