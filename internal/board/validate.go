package board

import "fmt"

// Limits that keep maps at a reasonable size.
const (
	MaxFields      = 1000
	MaxConnections = 4000
	MaxPoints      = 200 // per field
)

// Validate returns everything that stops the map from being played. An
// empty result means it is playable. The editor can show the list.
func (m Map) Validate() []string {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	if len(m.Fields) > MaxFields || len(m.Connections) > MaxConnections {
		return []string{"map is too large"}
	}
	s := m.Settings
	if s.StartCash < 0 || s.StartBonus < 0 || s.Bail < 0 {
		add("money settings must not be negative")
	}
	if s.PrisonTurns < 1 {
		add("prison needs at least 1 turn")
	}
	if s.DiceCount < 1 || s.DiceCount > 10 || s.DiceSides < 2 || s.DiceSides > 100 {
		add("dice must be 1 to 10 with 2 to 100 sides")
	}

	ids := map[string]bool{}
	hasPrison, needsPrison := false, false
	for _, f := range m.Fields {
		if f.ID == "" || ids[f.ID] {
			add("field ID %q is empty or used twice", f.ID)
		}
		ids[f.ID] = true
		hasPrison = hasPrison || f.Type == TypePrison
		needsPrison = needsPrison || f.Type == TypeGoToPrison

		if len(f.Shape) < 3 || len(f.Shape) > MaxPoints {
			add("field %q: shape needs 3 to %d points", f.ID, MaxPoints)
		}
		check, ok := types[f.Type]
		if !ok {
			add("field %q: unknown type %q", f.ID, f.Type)
		} else if err := check(f.Props); err != nil {
			add("field %q: %v", f.ID, err)
		}
	}
	if needsPrison && !hasPrison {
		add("a go_to_prison field needs a prison field")
	}
	if !ids[m.Start] {
		add("start field %q does not exist", m.Start)
	}

	next := map[string][]string{}
	directions := map[[2]string]bool{}
	for _, c := range m.Connections {
		if !ids[c.From] || !ids[c.To] {
			add("connection %q to %q uses an unknown field", c.From, c.To)
		}
		next[c.From] = append(next[c.From], c.To)
	}
	for _, c := range m.Connections {
		if len(next[c.From]) < 2 {
			continue
		}
		key := [2]string{c.From, c.Direction}
		if c.Direction == "" || directions[key] {
			add("crossing %q: every way needs its own direction name", c.From)
		}
		directions[key] = true
	}

	// Players must never get stuck, and every field must be reachable.
	reached := map[string]bool{m.Start: true}
	for queue := []string{m.Start}; len(queue) > 0; queue = queue[1:] {
		for _, to := range next[queue[0]] {
			if !reached[to] {
				reached[to] = true
				queue = append(queue, to)
			}
		}
	}
	for _, f := range m.Fields {
		if len(next[f.ID]) == 0 {
			add("field %q has no way out", f.ID)
		}
		if ids[m.Start] && !reached[f.ID] {
			add("field %q cannot be reached from the start", f.ID)
		}
	}
	return problems
}
