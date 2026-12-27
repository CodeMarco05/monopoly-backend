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
	rolled := &Rolling{Player: p, Dice: c.Dice(c.Board.Settings.DiceCount, c.Board.Settings.DiceSides)}
	if err := Emit(c, rolled); err != nil {
		return err
	}
	c.LastRoll = rolled.Dice
	entry := Entry{Type: LogRolled, Player: p.ID, Dice: rolled.Dice}
	if status := p.Status(StatusSpecialDice); status != nil {
		var bought SpecialDice
		if err := json.Unmarshal(status.Data, &bought); err != nil {
			return err
		}
		entry.Kind = bought.Kind
	}
	c.Record(entry)
	// With equal dice the player may roll again, once this move is done.
	c.Rolled = !(c.Board.Settings.DoublesRollAgain && doubles(c.LastRoll))
	p.Count(StatDiceRolls, 1)
	return walk(c, p, sum(c.LastRoll))
}

func doubles(dice []int) bool {
	return len(dice) > 1 && !slices.ContainsFunc(dice, func(d int) bool { return d != dice[0] })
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
			// Without automatic routes the player chooses on the spot.
			if !c.Board.Settings.AutoRoutes {
				return c.PushPhase(PhaseMove, Move{StepsLeft: steps, Ways: ways})
			}
			way, err := takeRoute(c, p, ways)
			if err != nil {
				return err
			}
			if err := step(c, p, way.To); err != nil {
				return err
			}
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
	c.Record(Entry{Type: LogMoved, Player: p.ID, From: p.Position, To: to})
	p.Position = to
	return Emit(c, &Stepped{Player: p, Field: field})
}
