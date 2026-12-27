// Package board describes game maps. A map is a directed graph: fields
// are the nodes and connections say where a player can walk from each.
package board

import "encoding/json"

// Map is the definition of a board, as built in the map editor.
type Map struct {
	Start       string       `json:"start"` // ID of the field players begin on
	Fields      []Field      `json:"fields"`
	Connections []Connection `json:"connections"`
	Settings    Settings     `json:"settings"`
}

// Field is one space on the board.
type Field struct {
	ID    string `json:"id"`
	Type  string `json:"type"` // a registered field type
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
	// Shape is the outline as a polygon in map coordinates, so a field can
	// have any form. The server only checks it, the UI draws it.
	Shape []Point `json:"shape"`
	// Props are the settings of the field type.
	Props json.RawMessage `json:"props,omitempty"`
}

// Point is a corner of a field.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Connection lets players walk from one field to another, one way. A
// field with several outgoing connections is a crossing.
type Connection struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Direction names the way at a crossing, like "left" or "harbor".
	Direction string `json:"direction,omitempty"`
}

// Settings are the rules of a map. They are the recommended preset, which
// a game can override when it is created. Keys missing in JSON keep the
// value of DefaultSettings.
type Settings struct {
	StartCash         int  `json:"start_cash"`
	StartBonus        int  `json:"start_bonus"` // paid for reaching the start field
	BailAllowed       bool `json:"bail_allowed"`
	Bail              int  `json:"bail"`
	PrisonTurns       int  `json:"prison_turns"`
	PrisonRent        bool `json:"prison_rent"`         // owners in prison still get rent
	BuildWithoutGroup bool `json:"build_without_group"` // houses without owning the whole group
	LoansEnabled      bool `json:"loans_enabled"`
	DiceCount         int  `json:"dice_count"`
	DiceSides         int  `json:"dice_sides"`
	// Rules turns on optional rules by name, each with its own settings.
	Rules map[string]json.RawMessage `json:"rules,omitempty"`
}

// DefaultSettings returns the settings of a new map.
func DefaultSettings() Settings {
	return Settings{
		StartCash:   1500,
		StartBonus:  200,
		BailAllowed: true,
		Bail:        50,
		PrisonTurns: 3,
		PrisonRent:  true,
		DiceCount:   2,
		DiceSides:   6,
	}
}

// UnmarshalJSON decodes a map over the default settings.
func (m *Map) UnmarshalJSON(data []byte) error {
	type plain Map // without this method
	p := plain{Settings: DefaultSettings()}
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*m = Map(p)
	return nil
}

// Field returns the field with this ID.
func (m Map) Field(id string) (Field, bool) {
	for _, f := range m.Fields {
		if f.ID == id {
			return f, true
		}
	}
	return Field{}, false
}

// Next returns the connections leading away from a field.
func (m Map) Next(id string) []Connection {
	var next []Connection
	for _, c := range m.Connections {
		if c.From == id {
			next = append(next, c)
		}
	}
	return next
}
