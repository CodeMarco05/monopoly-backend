package board_test

import (
	"strings"
	"testing"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/board/boardtest"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		change func(*board.Map)
		want   string // part of a problem, empty for a valid map
	}{
		{"valid", func(*board.Map) {}, ""},
		{"no start", func(m *board.Map) { m.Start = "x" }, "start field"},
		{"duplicate ID", func(m *board.Map) { m.Fields[1].ID = "start" }, "used twice"},
		{"unknown type", func(m *board.Map) { m.Fields[0].Type = "x" }, "unknown type"},
		{"bad props", func(m *board.Map) { m.Fields[2].Props = nil }, "needs a price"},
		{"flat shape", func(m *board.Map) { m.Fields[0].Shape = nil }, "shape"},
		{"unnamed way", func(m *board.Map) { m.Connections[1].Direction = "" }, "direction name"},
		{"dead end", func(m *board.Map) { m.Connections = m.Connections[:5] }, "no way out"},
		{"no prison", func(m *board.Map) { m.Fields[4].Type = board.TypePlain }, "prison field"},
		{"dice", func(m *board.Map) { m.Settings.DiceSides = 1 }, "dice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := boardtest.Crossing()
			tt.change(&m)
			got := strings.Join(m.Validate(), "; ")
			if (tt.want == "") != (got == "") || !strings.Contains(got, tt.want) {
				t.Errorf("problems = %q, want %q", got, tt.want)
			}
		})
	}
}
