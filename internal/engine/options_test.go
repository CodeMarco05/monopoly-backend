package engine

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// toShop moves the player, whose turn it is, from the start to the shop.
func toShop(g *game, id uuid.UUID) {
	g.t.Helper()
	g.roll = 2
	g.do(id, "roll", "")
	g.do(id, "choose_direction", `{"direction":"north"}`)
}

func TestWithoutAuctions(t *testing.T) {
	a := uuid.New()
	g := newGame(t, a)
	g.m.Settings.AuctionsEnabled = false
	toShop(g, a)
	g.options(a, "buy", "skip")
	g.do(a, "skip", "")
	g.options(a, "end_turn")
	if g.s.Owner("shop") != nil {
		t.Fatal("skipped property has an owner")
	}
}

func TestRentSettings(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)
	g.m.Settings.DoubleRentFullGroup = true
	g.m.Settings.RentPercent = 150
	g.m.Fields[2].Props = json.RawMessage(`{"price":100,"rent":10,"group":"red"}`)
	g.s.Player(a).Lots = []string{"shop"}
	g.s.Current = 1
	toShop(g, b)
	if got := g.s.Player(b).Cash; got != 1470 {
		t.Fatalf("cash %d, want 10 doubled and at 150 %%", got)
	}
}

func TestDoubleBonusOnStart(t *testing.T) {
	a := uuid.New()
	g := newGame(t, a)
	g.m.Settings.DoubleBonusOnStart = true
	g.s.Player(a).Position = "shop"
	g.roll = 1
	g.do(a, "roll", "")
	if got := g.s.Player(a).Cash; got != 1900 {
		t.Fatalf("cash %d", got)
	}
}

func TestDoublesRollAgain(t *testing.T) {
	a := uuid.New()
	g := newGame(t, a)
	g.m.Settings.DoublesRollAgain = true
	g.e.Dice = func(int, int) []int { return []int{2, 2} }
	g.m.Settings.DiceCount = 2
	g.s.Player(a).Position = "police"
	g.s.Player(a).Lots = []string{"shop"}
	g.do(a, "roll", "") // police -> jail -> start -> fork -> crossing
	g.do(a, "choose_direction", `{"direction":"north"}`)
	g.options(a, "roll")
}

func TestPrisonEndsDoubles(t *testing.T) {
	a := uuid.New()
	g := newGame(t, a)
	g.m.Settings.DoublesRollAgain = true
	g.s.Player(a).Position = "fork"

	g.e.Dice = func(int, int) []int { return []int{2, 2} }
	g.m.Connections = []board.Connection{{From: "fork", To: "jail"}, {From: "jail", To: "start"},
		{From: "start", To: "shop"}, {From: "shop", To: "police"}, {From: "police", To: "fork"}}
	g.do(a, "roll", "") // fork -> jail -> start -> shop -> police
	g.do(a, "pay_bail", "")
	g.options(a, "end_turn")
}

func TestBuildingSettings(t *testing.T) {
	a := uuid.New()
	g := newGame(t, a)
	props := json.RawMessage(`{"price":100,"rent":10,"group":"red","house_cost":50,"house_rents":[40,90]}`)
	g.m.Fields[2].Props = props
	g.m.Fields = append(g.m.Fields, board.Field{ID: "other", Type: board.TypeProperty, Props: props})
	g.s.Player(a).Lots = []string{"shop", "other"}
	g.m.Settings.EvenBuilding = true

	g.do(a, "build", `{"lot":"shop"}`)
	i := slices.IndexFunc(g.e.Options(g.m, g.s, a), func(o Option) bool { return o.Name == "build" })
	if got := g.e.Options(g.m, g.s, a)[i].Choices.([]string); !slices.Equal(got, []string{"other"}) {
		t.Fatalf("even building offers %v", got)
	}

	g.m.Settings.BuildingEnabled = false
	if offers(g, a, "build") {
		t.Fatal("building offered although disabled")
	}
}
