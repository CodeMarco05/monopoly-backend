package engine

import (
	"encoding/json"
	"errors"
	"slices"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// StatusPrison marks a player who is in prison. Its data is Prison.
const StatusPrison = "prison"

// Prison is the meta information of StatusPrison.
type Prison struct {
	Reason    string `json:"reason"`
	TurnsLeft int    `json:"turns_left"`
}

// PrisonRules holds everything about being in prison. No other module
// needs to know about it.
func PrisonRules(r *Registry) {
	r.Guard(func(_ *Context, p *Player, action string) bool {
		return action != "roll" || p.Status(StatusPrison) == nil
	})

	r.Action(Action{
		Name:  "pay_bail",
		Phase: PhaseTurn,
		Available: func(c *Context, p *Player) bool {
			rules := c.Board.Settings
			return rules.BailAllowed && c.IsTurn(p.ID) && p.Status(StatusPrison) != nil && p.Cash >= rules.Bail
		},
		Apply: func(c *Context, p *Player, _ json.RawMessage) error {
			p.Cash -= c.Board.Settings.Bail
			p.RemoveStatus(StatusPrison)
			c.Record(Entry{Type: LogLeftPrison, Player: p.ID, Kind: "bail", Amount: c.Board.Settings.Bail})
			return nil
		},
	})

	On(r, goToPrison)
	On(r, func(_ *Context, e *Hazard) error {
		e.Costs = e.Costs || e.Field.Type == board.TypeGoToPrison
		return nil
	})
	On(r, servePrisonTurn)
	On(r, func(c *Context, e *RentDue) error {
		if e.Owner.Status(StatusPrison) != nil && !c.Board.Settings.PrisonRent {
			e.Waived = true
		}
		return nil
	})
}

func goToPrison(c *Context, e *Landed) error {
	if e.Field.Type != board.TypeGoToPrison {
		return nil
	}
	i := slices.IndexFunc(c.Board.Fields, func(f board.Field) bool { return f.Type == board.TypePrison })
	if i < 0 {
		return errors.New("map has no prison")
	}
	c.Record(Entry{Type: LogSentToPrison, Player: e.Player.ID, From: e.Player.Position, To: c.Board.Fields[i].ID})
	e.Player.Position = c.Board.Fields[i].ID
	c.Rolled = true // no further roll, even after doubles
	e.Player.Count(StatPrisonVisits, 1)
	return e.Player.SetStatus(StatusPrison, c.Turn, Prison{
		Reason:    board.TypeGoToPrison,
		TurnsLeft: c.Board.Settings.PrisonTurns,
	})
}

// servePrisonTurn counts down the sentence at the end of a turn. The turn
// in which the player was sent there does not count.
func servePrisonTurn(c *Context, e *TurnEnding) error {
	status := e.Player.Status(StatusPrison)
	if status == nil || status.SinceTurn == c.Turn {
		return nil
	}
	var prison Prison
	if err := json.Unmarshal(status.Data, &prison); err != nil {
		return err
	}
	prison.TurnsLeft--
	if prison.TurnsLeft <= 0 {
		e.Player.RemoveStatus(StatusPrison)
		c.Record(Entry{Type: LogLeftPrison, Player: e.Player.ID, Kind: "served"})
		return nil
	}
	return e.Player.SetStatus(StatusPrison, status.SinceTurn, prison)
}
