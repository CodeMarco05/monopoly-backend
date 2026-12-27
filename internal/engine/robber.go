package engine

import (
	"encoding/json"
	"slices"

	"github.com/google/uuid"
)

// keyRobbery is the module data holding the latest Robbery.
const keyRobbery = "robbery"

// What a robber achieved.
const (
	RobberyFailed         = "failed"
	RobberyStoleLot       = "stole_lot"
	RobberyDestroyedHouse = "destroyed_house"
)

// Robbery is the result of the latest robber.
type Robbery struct {
	Turn    int       `json:"turn"`
	Thief   uuid.UUID `json:"thief"`
	Outcome string    `json:"outcome"`
	Victim  uuid.UUID `json:"victim"` // uuid.Nil if it failed
	Lot     string    `json:"lot"`    // empty if it failed
}

// LotChangedOwner is emitted when a lot is taken from a player.
type LotChangedOwner struct{ Lot string }

// Robber sells a robber who, with luck, steals a lot of another player or
// destroys one of their houses.
func Robber(r *Registry) {
	r.Action(Action{
		Name:  "buy_robber",
		Phase: PhaseTurn,
		// Once per turn, and only if there is something to take.
		Available: func(c *Context, p *Player) bool {
			s := c.Board.Settings
			var last Robbery
			if err := c.Load(keyRobbery, &last); err != nil {
				return false
			}
			stealable, _, err := targets(c, p)
			return err == nil && s.RobberEnabled && c.IsTurn(p.ID) && p.Cash >= s.RobberPrice &&
				last.Turn != c.Turn && len(stealable) > 0
		},
		Choices: func(c *Context, _ *Player) any {
			s := c.Board.Settings
			return map[string]int{"price": s.RobberPrice, "success_percent": s.RobberSuccessPercent}
		},
		Apply: rob,
	})
}

// targets returns the lots of other players, and those of them with houses.
func targets(c *Context, thief *Player) (lots, built []string, err error) {
	houses, err := Houses(c.State)
	for _, p := range c.Players {
		if p.ID == thief.ID {
			continue
		}
		for _, lot := range p.Lots {
			lots = append(lots, lot)
			if houses[lot] > 0 {
				built = append(built, lot)
			}
		}
	}
	return lots, built, err
}

func rob(c *Context, p *Player, _ json.RawMessage) error {
	p.Cash -= c.Board.Settings.RobberPrice
	result := Robbery{Turn: c.Turn, Thief: p.ID, Outcome: RobberyFailed}
	c.Record(Entry{Type: LogRobberHired, Player: p.ID, Amount: c.Board.Settings.RobberPrice})
	if c.Dice(1, 100)[0] > c.Board.Settings.RobberSuccessPercent {
		c.Record(Entry{Type: LogRobberyFailed, Player: p.ID})
		return c.Store(keyRobbery, result)
	}

	lots, built, err := targets(c, p)
	if err != nil {
		return err
	}
	pick := func(from []string) string { return from[c.Dice(1, len(from))[0]-1] }

	// With houses around it is a coin toss what the robber goes for.
	destroy := len(built) > 0 && c.Dice(1, 2)[0] == 2
	if destroy {
		result.Outcome, result.Lot = RobberyDestroyedHouse, pick(built)
	} else {
		result.Outcome, result.Lot = RobberyStoleLot, pick(lots)
	}
	victim := c.Owner(result.Lot)
	result.Victim = victim.ID
	entry := Entry{Type: LogLotStolen, Player: p.ID, Other: &victim.ID, Lot: result.Lot}
	if destroy {
		entry.Type = LogHouseDestroyed
	}
	c.Record(entry)

	if destroy {
		houses, err := Houses(c.State)
		if err != nil {
			return err
		}
		houses[result.Lot]--
		if err := c.Store(keyHouses, houses); err != nil {
			return err
		}
	} else {
		// Houses on the lot go to the thief with it.
		victim.Lots = slices.DeleteFunc(victim.Lots, func(l string) bool { return l == result.Lot })
		p.Lots = append(p.Lots, result.Lot)
		if err := Emit(c, &LotChangedOwner{Lot: result.Lot}); err != nil {
			return err
		}
	}
	return c.Store(keyRobbery, result)
}
