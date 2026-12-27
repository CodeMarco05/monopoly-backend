package engine

import (
	"encoding/json"
	"slices"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// StatusSpecialDice marks a player who bought special dice for this turn.
// Its data is SpecialDice.
const StatusSpecialDice = "special_dice"

// The kinds of special dice.
const (
	DiceLucky = "lucky" // higher numbers are more likely
	DiceCheat = "cheat" // fields that cost something are less likely
)

// SpecialDice is the meta information of StatusSpecialDice.
type SpecialDice struct {
	Kind string `json:"kind"`
}

// specialDice describes one kind of dice. Both work by rolling several
// times and keeping the best result.
type specialDice struct {
	kind  string
	offer func(board.Settings) (enabled bool, price, rolls int)
	// cooldown is how many turns pass before they can be bought again.
	cooldown func(board.Settings) int
	// score rates a roll, higher is better.
	score func(c *Context, p *Player, dice []int) (float64, error)
}

var specialDiceKinds = []specialDice{
	{
		kind:     DiceLucky,
		cooldown: func(s board.Settings) int { return s.LuckyDiceCooldown },
		offer: func(s board.Settings) (bool, int, int) {
			return s.LuckyDiceEnabled, s.LuckyDicePrice, s.LuckyDiceRolls
		},
		score: func(_ *Context, _ *Player, dice []int) (float64, error) { return float64(sum(dice)), nil },
	},
	{
		kind:     DiceCheat,
		cooldown: func(s board.Settings) int { return s.CheatDiceCooldown },
		offer: func(s board.Settings) (bool, int, int) {
			return s.CheatDiceEnabled, s.CheatDicePrice, s.CheatDiceRolls
		},
		score: func(c *Context, p *Player, dice []int) (float64, error) {
			risk, err := riskOf(c, p, sum(dice))
			return -risk, err
		},
	},
}

// cooldownName is the key in Player.Cooldowns, like "lucky_dice".
func (d specialDice) cooldownName() string { return d.kind + "_dice" }

// PowerDice sells dice that improve the rolls of one turn.
func PowerDice(r *Registry) {
	for _, d := range specialDiceKinds {
		r.Action(Action{
			Name:  "buy_" + d.kind + "_dice",
			Phase: PhaseTurn,
			// One kind per turn, bought before rolling.
			Available: func(c *Context, p *Player) bool {
				enabled, price, _ := d.offer(c.Board.Settings)
				return enabled && c.IsTurn(p.ID) && !c.Rolled && p.Cash >= price &&
					p.Cooldowns[d.cooldownName()] == 0 &&
					p.Status(StatusSpecialDice) == nil && c.Allowed(p, "roll")
			},
			Choices: func(c *Context, _ *Player) any {
				_, price, _ := d.offer(c.Board.Settings)
				return map[string]int{"price": price}
			},
			Apply: func(c *Context, p *Player, _ json.RawMessage) error {
				_, price, _ := d.offer(c.Board.Settings)
				p.Cash -= price
				p.Cooldown(d.cooldownName(), d.cooldown(c.Board.Settings))
				c.Record(Entry{Type: LogBoughtDice, Player: p.ID, Kind: d.kind, Amount: price})
				return p.SetStatus(StatusSpecialDice, c.Turn, SpecialDice{Kind: d.kind})
			},
		})
	}

	On(r, improveRoll)
	On(r, func(_ *Context, e *TurnEnding) error {
		e.Player.RemoveStatus(StatusSpecialDice)
		return nil
	})
}

func improveRoll(c *Context, e *Rolling) error {
	status := e.Player.Status(StatusSpecialDice)
	if status == nil {
		return nil
	}
	var bought SpecialDice
	if err := json.Unmarshal(status.Data, &bought); err != nil {
		return err
	}
	i := slices.IndexFunc(specialDiceKinds, func(d specialDice) bool { return d.kind == bought.Kind })
	if i < 0 {
		return nil
	}
	d := specialDiceKinds[i]

	best, err := d.score(c, e.Player, e.Dice)
	if err != nil {
		return err
	}
	_, _, rolls := d.offer(c.Board.Settings)
	for range rolls - 1 {
		dice := c.Dice(c.Board.Settings.DiceCount, c.Board.Settings.DiceSides)
		score, err := d.score(c, e.Player, dice)
		if err != nil {
			return err
		}
		if score > best {
			best, e.Dice = score, dice
		}
	}
	return nil
}

// riskOf is the share of the fields, reachable with this many steps, that
// would cost the player something. At crossings every way counts.
func riskOf(c *Context, p *Player, steps int) (float64, error) {
	ends := map[string]bool{p.Position: true}
	for range steps {
		next := map[string]bool{}
		for id := range ends {
			for _, way := range c.Board.Next(id) {
				next[way.To] = true
			}
		}
		ends = next
	}
	if len(ends) == 0 {
		return 0, nil
	}
	costly := 0
	for id := range ends {
		field, _ := c.Board.Field(id)
		hazard := &Hazard{Player: p, Field: field}
		if err := Emit(c, hazard); err != nil {
			return 0, err
		}
		if hazard.Costs {
			costly++
		}
	}
	return float64(costly) / float64(len(ends)), nil
}

func sum(dice []int) int {
	total := 0
	for _, die := range dice {
		total += die
	}
	return total
}
