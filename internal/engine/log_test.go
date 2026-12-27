package engine

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

func TestLog(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)
	g.s.Player(b).Lots = []string{"shop"}
	logged := func(want ...string) {
		t.Helper()
		var got []string
		for _, e := range g.s.Log {
			got = append(got, e.Type)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("log %v, want %v", got, want)
		}
	}

	g.roll = 2
	g.do(a, "roll", "")
	logged(LogRolled, LogMoved) // stops at the crossing
	g.do(a, "choose_direction", `{"direction":"north"}`)
	logged(LogMoved, LogPaidRent) // only what this move did
	if rent := g.s.Log[1]; rent.Player != a || *rent.Other != b || rent.Amount != 10 || rent.Lot != "shop" {
		t.Fatalf("unexpected entry: %+v", rent)
	}
	g.do(a, "end_turn", "")
	logged(LogTurnStarted)
}
