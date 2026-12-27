package engine

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/board/boardtest"
)

type game struct {
	t    *testing.T
	e    *Engine
	m    board.Map
	s    State
	roll int // what the next roll shows
}

func newGame(t *testing.T, ids ...uuid.UUID) *game {
	m := boardtest.Crossing()
	g := &game{t: t, e: New(Rules()...), m: m, s: NewState(m, ids)}
	g.e.Dice = func(int, int) []int { return []int{g.roll} }
	return g
}

func (g *game) do(id uuid.UUID, action, params string) {
	g.t.Helper()
	next, err := g.e.Apply(g.m, g.s, id, action, json.RawMessage(params))
	if err != nil {
		g.t.Fatalf("%s: %v", action, err)
	}
	g.s = next
}

func (g *game) options(id uuid.UUID, want ...string) {
	g.t.Helper()
	var got []string
	for _, o := range g.e.Options(g.m, g.s, id) {
		if o.Name != "propose_trade" {
			got = append(got, o.Name)
		}
	}
	if !slices.Equal(got, want) {
		g.t.Fatalf("got options %v, want %v", got, want)
	}
}

func TestCrossingBuyAndRent(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)

	g.options(a, "roll")
	g.options(b)
	g.roll = 2
	g.do(a, "roll", "")
	g.options(a, "choose_direction")
	if _, err := g.e.Apply(g.m, g.s, a, "choose_direction", json.RawMessage(`{"direction":"up"}`)); !errors.Is(err, ErrInvalidMove) {
		t.Fatalf("unknown direction: got %v", err)
	}
	g.do(a, "choose_direction", `{"direction":"north"}`)
	g.options(a, "buy", "start_auction")
	g.do(a, "buy", "")
	g.options(a, "end_turn")
	g.do(a, "end_turn", "")

	g.do(b, "roll", "")
	g.do(b, "choose_direction", `{"direction":"north"}`)
	if got := []int{g.s.Player(a).Cash, g.s.Player(b).Cash}; !slices.Equal(got, []int{1410, 1490}) {
		t.Fatalf("cash after rent: %v", got)
	}
	owner, payer := g.s.Player(a).Stats, g.s.Player(b).Stats
	if owner[StatPropertiesBought] != 1 || owner[StatRentCollected] != 10 || payer[StatRentPaid] != 10 {
		t.Fatalf("stats: owner %v, payer %v", owner, payer)
	}
	g.do(b, "end_turn", "")

	// Walking over the start pays the bonus.
	g.roll = 1
	g.do(a, "roll", "")
	if p := g.s.Player(a); p.Position != "start" || p.Cash != 1610 {
		t.Fatalf("unexpected player: %+v", p)
	}
}

func TestAuction(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	g := newGame(t, a, b, c)
	g.roll = 2
	g.do(a, "roll", "")
	g.do(a, "choose_direction", `{"direction":"north"}`)
	g.do(a, "start_auction", "")

	g.options(a, "bid", "pass")
	g.do(b, "bid", `{"amount":100}`)
	g.options(b)
	for _, params := range []string{`{"amount":100}`, `{"amount":9999}`, `{}`, ``} {
		if _, err := g.e.Apply(g.m, g.s, c, "bid", json.RawMessage(params)); !errors.Is(err, ErrInvalidMove) {
			t.Fatalf("bid %s: got %v", params, err)
		}
	}
	if _, err := g.e.Apply(g.m, g.s, a, "end_turn", nil); !errors.Is(err, ErrNotAvailable) {
		t.Fatalf("end_turn during auction: got %v", err)
	}

	g.do(a, "pass", "")
	g.do(c, "pass", "")
	g.options(a, "end_turn")
	if winner := g.s.Player(b); winner.Cash != 1400 || g.s.Owner("shop") != winner {
		t.Fatalf("unexpected winner: %+v", winner)
	}
}

func TestPrison(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)
	g.roll = 2
	g.do(a, "roll", "")
	g.do(a, "choose_direction", `{"direction":"south"}`)

	if p := g.s.Player(a); p.Position != "jail" || p.Status(StatusPrison) == nil {
		t.Fatalf("not in prison: %+v", p)
	}
	g.options(a, "end_turn", "pay_bail")
	g.do(a, "end_turn", "")

	g.s = skipTurn(t, g, b)
	free, err := g.e.Apply(g.m, g.s, a, "pay_bail", nil)
	if err != nil {
		t.Fatal(err)
	}
	if free.Player(a).Status(StatusPrison) != nil || g.s.Player(a).Status(StatusPrison) == nil {
		t.Fatal("pay_bail must free the player and leave the old state alone")
	}

	// Without bail the player is free after three more turns.
	for turn := range 3 {
		if g.s.Player(a).Status(StatusPrison) == nil {
			t.Fatalf("freed too early, after %d turns", turn)
		}
		g.do(a, "end_turn", "")
		if turn < 2 {
			g.s = skipTurn(t, g, b)
		}
	}
	if g.s.Player(a).Status(StatusPrison) != nil {
		t.Fatal("still in prison")
	}
}

// skipTurn hands the turn from player id back without moving them.
func skipTurn(t *testing.T, g *game, id uuid.UUID) State {
	t.Helper()
	s, err := clone(g.s)
	if err != nil {
		t.Fatal(err)
	}
	if !s.IsTurn(id) {
		return s
	}
	s.Rolled = true
	s, err = g.e.Apply(g.m, s, id, "end_turn", nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
