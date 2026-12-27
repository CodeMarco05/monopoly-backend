package engine

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// keyDamage is the module data holding the Damage per lot.
const keyDamage = "damage"

// Damage lowers the value of a lot.
type Damage struct {
	Percent int `json:"percent"` // taken off price and rent
	// UntilTurn is the last turn the damage lasts, 0 for the whole game.
	UntilTurn int `json:"until_turn"`
}

// Attack sells a strike on a field that lowers the value of the properties
// on and around it.
func Attack(r *Registry) {
	r.Action(Action{
		Name:  "buy_attack",
		Phase: PhaseTurn,
		// Once per turn.
		Available: func(c *Context, p *Player) bool {
			s := c.Board.Settings
			var last int
			err := c.Load(keyLastAttack, &last)
			return err == nil && s.AttackEnabled && c.IsTurn(p.ID) && p.Cash >= s.AttackPrice &&
				last != c.Turn && len(properties(c.Board)) > 0
		},
		Choices: func(c *Context, _ *Player) any {
			s := c.Board.Settings
			return AttackChoices{
				Price: s.AttackPrice, Percent: s.AttackDamagePercent,
				Radius: s.AttackRadius, Turns: s.AttackTurns, Lots: properties(c.Board),
			}
		},
		Apply: attack,
	})

	On(r, func(c *Context, e *Pricing) error {
		damage, err := Damaged(c.State)
		e.Price -= e.Price * damage[e.Field.ID].Percent / 100
		return err
	})
	On(r, func(c *Context, e *RentDue) error {
		damage, err := Damaged(c.State)
		e.Amount -= e.Amount * damage[e.Field.ID].Percent / 100
		return err
	})
	On(r, repair)
}

// AttackChoices are the choices of buy_attack.
type AttackChoices struct {
	Price   int      `json:"price"`
	Percent int      `json:"percent"`
	Radius  int      `json:"radius"`
	Turns   int      `json:"turns"`
	Lots    []string `json:"lots"` // possible targets
}

// keyLastAttack is the turn of the latest attack.
const keyLastAttack = "last_attack"

// Damaged returns the damaged lots.
func Damaged(s *State) (map[string]Damage, error) {
	damage := map[string]Damage{}
	err := s.Load(keyDamage, &damage)
	return damage, err
}

func properties(m board.Map) []string {
	var lots []string
	for _, f := range m.Fields {
		if f.Type == board.TypeProperty {
			lots = append(lots, f.ID)
		}
	}
	return lots
}

// around returns the fields at most radius connections away from a field,
// in either direction, including itself.
func around(m board.Map, id string, radius int) map[string]bool {
	found := map[string]bool{id: true}
	edge := []string{id}
	for range radius {
		var next []string
		for _, c := range m.Connections {
			for _, pair := range [][2]string{{c.From, c.To}, {c.To, c.From}} {
				if slices.Contains(edge, pair[0]) && !found[pair[1]] {
					found[pair[1]] = true
					next = append(next, pair[1])
				}
			}
		}
		edge = next
	}
	return found
}

func attack(c *Context, p *Player, params json.RawMessage) error {
	in, err := decode[struct {
		Lot string `json:"lot"`
	}](params)
	if err != nil {
		return err
	}
	targets := properties(c.Board)
	if !slices.Contains(targets, in.Lot) {
		return fmt.Errorf("%w: choose a property", ErrInvalidMove)
	}
	s := c.Board.Settings
	damage, err := Damaged(c.State)
	if err != nil {
		return err
	}

	hit := Damage{Percent: s.AttackDamagePercent}
	if s.AttackTurns > 0 {
		hit.UntilTurn = c.Turn + s.AttackTurns - 1
	}
	area := around(c.Board, in.Lot, s.AttackRadius)
	var lots []string
	for _, lot := range targets {
		if area[lot] {
			lots = append(lots, lot)
			damage[lot] = hit // a new attack replaces the old damage
		}
	}

	p.Cash -= s.AttackPrice
	c.Record(Entry{Type: LogAttack, Player: p.ID, Lot: in.Lot, Lots: lots, Amount: s.AttackPrice, Percent: hit.Percent})
	if err := c.Store(keyDamage, damage); err != nil {
		return err
	}
	return c.Store(keyLastAttack, c.Turn)
}

// repair ends damage whose time is over.
func repair(c *Context, e *TurnEnding) error {
	damage, err := Damaged(c.State)
	if err != nil {
		return err
	}
	var restored []string
	for _, lot := range slices.Sorted(maps.Keys(damage)) {
		if until := damage[lot].UntilTurn; until != 0 && until <= c.Turn {
			delete(damage, lot)
			restored = append(restored, lot)
		}
	}
	if restored == nil {
		return nil
	}
	c.Record(Entry{Type: LogValueRestored, Player: e.Player.ID, Lots: restored})
	return c.Store(keyDamage, damage)
}
