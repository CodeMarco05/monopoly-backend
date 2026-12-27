package engine

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

func TestBuild(t *testing.T) {
	for _, withoutGroup := range []bool{false, true} {
		a, b := uuid.New(), uuid.New()
		g := newGame(t, a, b)
		g.m.Settings.BuildWithoutGroup = withoutGroup
		props := json.RawMessage(`{"price":100,"rent":10,"group":"red","house_cost":50,"house_rents":[40]}`)
		g.m.Fields[2].Props = props // shop
		g.m.Fields = append(g.m.Fields, board.Field{ID: "other", Type: board.TypeProperty, Props: props})
		g.s.Player(a).Lots = []string{"shop"}

		if got := offers(g, a, "build"); got != withoutGroup {
			t.Fatalf("without group %v: build offered = %v", withoutGroup, got)
		}
		if !withoutGroup {
			g.s.Player(a).Lots = []string{"shop", "other"}
		}
		g.do(a, "build", `{"lot":"shop"}`)
		if houses, err := Houses(&g.s); err != nil || houses["shop"] != 1 || g.s.Player(a).Cash != 1450 {
			t.Fatalf("unexpected state: %+v", g.s)
		}

		// The rent follows the houses.
		g.roll = 2
		g.do(a, "roll", "")
		g.do(a, "choose_direction", `{"direction":"north"}`)
		g.do(a, "end_turn", "")
		g.do(b, "roll", "")
		g.do(b, "choose_direction", `{"direction":"north"}`)
		if got := g.s.Player(b).Cash; got != 1460 {
			t.Fatalf("cash after rent: %d", got)
		}
	}
}

func TestPrisonSettings(t *testing.T) {
	for _, allowed := range []bool{false, true} {
		a, b := uuid.New(), uuid.New()
		g := newGame(t, a, b)
		g.m.Settings.BailAllowed = allowed
		g.m.Settings.PrisonRent = allowed
		if err := g.s.Player(a).SetStatus(StatusPrison, 0, Prison{TurnsLeft: 3}); err != nil {
			t.Fatal(err)
		}
		g.s.Player(a).Lots = []string{"shop"}

		if got := offers(g, a, "pay_bail"); got != allowed {
			t.Fatalf("bail allowed %v: pay_bail offered = %v", allowed, got)
		}

		g.do(a, "end_turn", "")
		g.roll = 2
		g.do(b, "roll", "")
		g.do(b, "choose_direction", `{"direction":"north"}`)
		want := 1500
		if allowed {
			want = 1490
		}
		if got := g.s.Player(b).Cash; got != want {
			t.Fatalf("prison rent %v: cash %d, want %d", allowed, got, want)
		}
	}
}

func offers(g *game, id uuid.UUID, action string) bool {
	return slices.ContainsFunc(g.e.Options(g.m, g.s, id), func(o Option) bool { return o.Name == action })
}
