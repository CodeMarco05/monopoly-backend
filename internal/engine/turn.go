package engine

import "encoding/json"

// PhaseTurn is the normal phase, in which one player has their turn.
const PhaseTurn = "turn"

// Turns passes the turn from player to player.
func Turns(r *Registry) {
	r.Action(Action{
		Name:  "end_turn",
		Phase: PhaseTurn,
		// A player has to roll first, unless a rule forbids rolling.
		Available: func(c *Context, p *Player) bool {
			return c.IsTurn(p.ID) && (c.Rolled || !c.Allowed(p, "roll"))
		},
		Apply: func(c *Context, p *Player, _ json.RawMessage) error {
			if err := Emit(c, &TurnEnding{Player: p}); err != nil {
				return err
			}
			c.Current = (c.Current + 1) % len(c.Players)
			c.Turn++
			c.Rolled = false
			return nil
		},
	})
}
