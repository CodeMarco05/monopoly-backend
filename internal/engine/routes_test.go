package engine

import (
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

func TestRoutes(t *testing.T) {
	a := uuid.New()
	g := newGame(t, a)
	g.m.Settings.AutoRoutes = true
	g.m.Settings.RouteChangePercent = 10
	// A third way out of the fork.
	g.m.Fields = append(g.m.Fields, board.Field{ID: "park", Type: board.TypePlain})
	g.m.Connections = append(g.m.Connections,
		board.Connection{From: "fork", To: "park", Direction: "east"},
		board.Connection{From: "park", To: "start"})

	// pass walks from the start over the fork and returns where it ends.
	pass := func() string {
		t.Helper()
		g.s.Player(a).Position = "start"
		g.s.Player(a).Statuses = nil
		g.s.Rolled, g.s.Phases = false, []Phase{{Name: PhaseTurn}}
		g.roll = 2
		g.do(a, "roll", "")
		return g.s.Player(a).Position
	}
	want := func(field string) {
		t.Helper()
		if got := pass(); got != field {
			t.Fatalf("went to %s, want %s", got, field)
		}
	}

	// police sends on to jail.
	for _, field := range []string{"shop", "jail", "park", "shop"} {
		want(field)
	}

	// The next one would be south. Paying 10 % goes east instead.
	g.s.Rolled, g.s.Phases, g.s.Player(a).Position = false, []Phase{{Name: PhaseTurn}}, "start"
	g.s.Player(a).Cash = 500
	g.do(a, "set_route", `{"field":"fork","direction":"east"}`)
	if g.s.Player(a).Cash != 500 {
		t.Fatal("charged before passing the crossing")
	}
	want("park")
	if got := g.s.Player(a).Cash; got != 450 {
		t.Fatalf("cash %d, want 450", got)
	}
	want("jail") // the rotation was not used up

	// Picking the way that comes anyway costs nothing.
	g.s.Rolled, g.s.Phases, g.s.Player(a).Position = false, []Phase{{Name: PhaseTurn}}, "start"
	g.do(a, "set_route", `{"field":"fork","direction":"east"}`)
	if offers(g, a, "clear_route") {
		t.Fatal("free way stored as a paid one")
	}
}
