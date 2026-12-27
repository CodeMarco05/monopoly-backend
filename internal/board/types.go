package board

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
)

// The built-in field types.
const (
	TypePlain      = "plain"
	TypeProperty   = "property"
	TypeTax        = "tax"
	TypePrison     = "prison"
	TypeGoToPrison = "go_to_prison"
)

// Property holds the settings of a property field.
type Property struct {
	Price int    `json:"price"`
	Rent  int    `json:"rent"`
	Group string `json:"group,omitempty"`
	// HouseRents is the rent with 1, 2, ... houses. Empty means no houses
	// can be built.
	HouseCost  int   `json:"house_cost,omitempty"`
	HouseRents []int `json:"house_rents,omitempty"`
}

// Tax holds the settings of a tax field.
type Tax struct {
	Amount int `json:"amount"`
}

// types maps every field type to the check of its props. To add a field
// type, add it here and give it an effect in the engine.
var types = map[string]func(json.RawMessage) error{
	TypePlain:      noProps,
	TypePrison:     noProps,
	TypeGoToPrison: noProps,
	TypeProperty: func(raw json.RawMessage) error {
		var p Property
		if json.Unmarshal(raw, &p) != nil || p.Price <= 0 || p.Rent < 0 {
			return errors.New("needs a price above 0 and a rent of 0 or more")
		}
		if len(p.HouseRents) > 0 && (p.HouseCost <= 0 || slices.Min(p.HouseRents) < 0) {
			return errors.New("houses need a cost above 0 and rents of 0 or more")
		}
		return nil
	},
	TypeTax: func(raw json.RawMessage) error {
		var t Tax
		if json.Unmarshal(raw, &t) != nil || t.Amount <= 0 {
			return errors.New("needs an amount above 0")
		}
		return nil
	},
}

func noProps(json.RawMessage) error { return nil }

// Types returns the names of all field types, for the map editor.
func Types() []string {
	return slices.Sorted(maps.Keys(types))
}
