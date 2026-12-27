package engine

import (
	"encoding/json"
	"fmt"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// keyHouses is the module data holding the houses per lot.
const keyHouses = "houses"

// Building lets players put houses on their lots, which raises the rent.
func Building(r *Registry) {
	r.Action(Action{
		Name:      "build",
		Phase:     PhaseTurn,
		Available: func(c *Context, p *Player) bool { return c.IsTurn(p.ID) && len(buildableLots(c, p)) > 0 },
		Choices:   func(c *Context, p *Player) any { return buildableLots(c, p) },
		// Apply adds one house to a lot.
		Apply: func(c *Context, p *Player, params json.RawMessage) error {
			in, err := decode[struct {
				Lot string `json:"lot"`
			}](params)
			if err != nil {
				return err
			}
			property, ok := buildable(c, p, in.Lot)
			if !ok {
				return fmt.Errorf("%w: cannot build on %q", ErrInvalidMove, in.Lot)
			}
			houses, err := Houses(c.State)
			if err != nil {
				return err
			}
			p.Cash -= property.HouseCost
			houses[in.Lot]++
			return c.Store(keyHouses, houses)
		},
	})

	On(r, func(c *Context, e *RentDue) error {
		var property board.Property
		if err := json.Unmarshal(e.Field.Props, &property); err != nil {
			return err
		}
		houses, err := Houses(c.State)
		if n := min(houses[e.Field.ID], len(property.HouseRents)); n > 0 {
			e.Amount = property.HouseRents[n-1]
		}
		return err
	})
}

// Houses returns the number of houses per lot.
func Houses(s *State) (map[string]int, error) {
	houses := map[string]int{}
	err := s.Load(keyHouses, &houses)
	return houses, err
}

func buildableLots(c *Context, p *Player) []string {
	var lots []string
	for _, lot := range p.Lots {
		if _, ok := buildable(c, p, lot); ok {
			lots = append(lots, lot)
		}
	}
	return lots
}

// buildable reports whether the player can put another house on the lot.
func buildable(c *Context, p *Player, lot string) (board.Property, bool) {
	var property board.Property
	field, ok := c.Board.Field(lot)
	if !ok || field.Type != board.TypeProperty || json.Unmarshal(field.Props, &property) != nil {
		return property, false
	}
	houses, err := Houses(c.State)
	if err != nil || c.Owner(lot) != p || houses[lot] >= len(property.HouseRents) || p.Cash < property.HouseCost {
		return property, false
	}
	return property, c.Board.Settings.BuildWithoutGroup || ownsGroup(c, p, property.Group)
}

// ownsGroup reports whether the player owns every property of a group. A
// property without a group counts as complete on its own.
func ownsGroup(c *Context, p *Player, group string) bool {
	if group == "" {
		return true
	}
	for _, f := range c.Board.Fields {
		var property board.Property
		if f.Type != board.TypeProperty || json.Unmarshal(f.Props, &property) != nil {
			continue
		}
		if property.Group == group && c.Owner(f.ID) != p {
			return false
		}
	}
	return true
}
