package engine

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// PhaseMove is active while a player stands at a crossing. Its data is Move.
const PhaseMove = "move"

// Move is the meta information of PhaseMove.
type Move struct {
	StepsLeft int                `json:"steps_left"`
	Ways      []board.Connection `json:"ways"`
}

// Movement lets players roll the dice and walk across the map.
func Movement(r *Registry) {
	r.Action(Action{
		Name:      "roll",
		Phase:     PhaseTurn,
		Available: func(c *Context, p *Player) bool { return c.IsTurn(p.ID) && !c.Rolled },
		Apply:     roll,
	})
	r.Action(Action{
		Name:      "choose_direction",
		Phase:     PhaseMove,
		Available: func(c *Context, p *Player) bool { return c.IsTurn(p.ID) },
		Choices: func(c *Context, _ *Player) any {
			var move Move
			if json.Unmarshal(c.Phase().Data, &move) != nil {
				return nil
			}
			return move.Ways
		},
		Apply: chooseDirection,
	})
}

func roll(c *Context, p *Player, _ json.RawMessage) error {
	c.LastRoll = c.Dice(c.Board.Settings.DiceCount, c.Board.Settings.DiceSides)
	c.Rolled = true
	steps := 0
	for _, die := range c.LastRoll {
		steps += die
	}
	return walk(c, p, steps)
}

func chooseDirection(c *Context, p *Player, params json.RawMessage) error {
	in, err := decode[struct {
		Direction string `json:"direction"`
	}](params)
	if err != nil {
		return err
	}
	var move Move
	if err := json.Unmarshal(c.Phase().Data, &move); err != nil {
		return err
	}
	i := slices.IndexFunc(move.Ways, func(w board.Connection) bool { return w.Direction == in.Direction })
	if i < 0 {
		return fmt.Errorf("%w: unknown direction %q", ErrInvalidMove, in.Direction)
	}
	c.PopPhase()
	if err := step(c, p, move.Ways[i].To); err != nil {
		return err
	}
	return walk(c, p, move.StepsLeft-1)
}

// walk moves field by field. It stops at a crossing to ask for the
// direction, and emits Landed after the last step.
func walk(c *Context, p *Player, steps int) error {
	for ; steps > 0; steps-- {
		ways := c.Board.Next(p.Position)
		switch len(ways) {
		case 0:
			return fmt.Errorf("field %q has no way out", p.Position)
		case 1:
			if err := step(c, p, ways[0].To); err != nil {
				return err
			}
		default:
			return c.PushPhase(PhaseMove, Move{StepsLeft: steps, Ways: ways})
		}
	}
	field, ok := c.Board.Field(p.Position)
	if !ok {
		return fmt.Errorf("unknown field %q", p.Position)
	}
	return Emit(c, &Landed{Player: p, Field: field})
}

func step(c *Context, p *Player, to string) error {
	field, ok := c.Board.Field(to)
	if !ok {
		return fmt.Errorf("unknown field %q", to)
	}
	p.Position = to
	return Emit(c, &Stepped{Player: p, Field: field})
}
