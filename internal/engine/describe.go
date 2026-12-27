package engine

import (
	"encoding/json"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// FieldInfo is everything about one field at this point of a game, with
// all rules applied.
type FieldInfo struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
	Model string `json:"model,omitempty"`
	// Visitors are the players standing on the field.
	Visitors []uuid.UUID `json:"visitors"`

	Property *PropertyInfo `json:"property,omitempty"`
	Tax      int           `json:"tax,omitempty"`
}

// PropertyInfo are the current values of a property.
type PropertyInfo struct {
	Group      string     `json:"group"`
	OwnerID    *uuid.UUID `json:"owner_id"`
	BasePrice  int        `json:"base_price"` // as on the map
	Price      int        `json:"price"`      // what it costs now
	Rent       int        `json:"rent"`       // what a visitor pays now
	Houses     int        `json:"houses"`
	HouseCost  int        `json:"house_cost"`
	HouseRents []int      `json:"house_rents"`
	Damage     *Damage    `json:"damage"`
}

// Describe returns the current values of a field. ok is false if the map
// has no such field.
func (e *Engine) Describe(m board.Map, s State, fieldID string) (info FieldInfo, ok bool, err error) {
	field, ok := m.Field(fieldID)
	if !ok {
		return info, false, nil
	}
	c := &Context{State: &s, Board: m, Dice: e.Dice, engine: e}
	info = FieldInfo{
		ID: field.ID, Type: field.Type, Name: field.Name, Color: field.Color, Model: field.Model,
		Visitors: []uuid.UUID{},
	}
	for _, p := range s.Players {
		if p.Position == fieldID {
			info.Visitors = append(info.Visitors, p.ID)
		}
	}
	switch field.Type {
	case board.TypeTax:
		var tax board.Tax
		err = json.Unmarshal(field.Props, &tax)
		info.Tax = tax.Amount
	case board.TypeProperty:
		info.Property, err = describeProperty(c, field)
	}
	return info, true, err
}

func describeProperty(c *Context, f board.Field) (*PropertyInfo, error) {
	var property board.Property
	if err := json.Unmarshal(f.Props, &property); err != nil {
		return nil, err
	}
	houses, err := Houses(c.State)
	if err != nil {
		return nil, err
	}
	damage, err := Damaged(c.State)
	if err != nil {
		return nil, err
	}
	price := &Pricing{Field: f, Price: property.Price}
	if err := Emit(c, price); err != nil {
		return nil, err
	}
	info := &PropertyInfo{
		Group: property.Group, BasePrice: property.Price, Price: price.Price,
		Houses: houses[f.ID], HouseCost: property.HouseCost, HouseRents: append([]int{}, property.HouseRents...),
	}
	if d, ok := damage[f.ID]; ok {
		info.Damage = &d
	}

	// Without an owner, show what the rent would be for a plain one.
	owner := c.Owner(f.ID)
	if owner != nil {
		info.OwnerID = &owner.ID
	} else {
		owner = &Player{}
	}
	rent, err := rentFor(c, nil, owner, f)
	if err != nil {
		return nil, err
	}
	if !rent.Waived {
		info.Rent = rent.Amount
	}
	return info, nil
}
