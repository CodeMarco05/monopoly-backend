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
	// Model refers to the 3D model of the field, for example a URL of a
	// glTF file. The server only stores it.
	Model string `json:"model,omitempty"`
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
