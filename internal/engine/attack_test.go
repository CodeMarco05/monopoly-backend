package engine

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

func TestAttack(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)
	g.options(a, "roll") // off by default
	s := &g.m.Settings
	s.AttackEnabled, s.AttackPrice, s.AttackDamagePercent, s.AttackRadius, s.AttackTurns = true, 100, 40, 0, 3

	g.do(a, "buy_attack", `{"lot":"shop"}`)
	if e := g.s.Log[0]; e.Type != LogAttack || !slices.Equal(e.Lots, []string{"shop"}) || g.s.Player(a).Cash != 1400 {
		t.Fatalf("unexpected: %+v", g.s)
	}
	if offers(g, a, "buy_attack") {
		t.Fatal("attack offered twice in a turn")
	}

	// The damaged property is cheaper.
	toShop(g, a)
	g.do(a, "buy", "")
	if got := g.s.Player(a).Cash; got != 1340 {
		t.Fatalf("cash %d, want a price of 60", got)
	}
	g.do(a, "end_turn", "")

	// And its rent lower.
	toShop(g, b)
	if got := g.s.Player(b).Cash; got != 1494 {
		t.Fatalf("cash %d, want a rent of 6", got)
	}
	g.do(b, "end_turn", "")

	// The third turn is the last one with damage.
	g.roll = 1
	g.do(a, "roll", "")
	g.do(a, "end_turn", "")
	damage, err := Damaged(&g.s)
	if err != nil || len(damage) != 0 {
		t.Fatalf("damage left: %v %v", damage, err)
	}
	if !slices.ContainsFunc(g.s.Log, func(e Entry) bool { return e.Type == LogValueRestored }) {
		t.Fatalf("no restore logged: %+v", g.s.Log)
	}
}

func TestAttackRadius(t *testing.T) {
	m := newGame(t, uuid.New()).m
	// police and fork are next to each other, shop is two steps away.
	if got := around(m, "police", 1); !got["fork"] || !got["jail"] || got["shop"] {
		t.Fatalf("radius 1: %v", got)
	}
	if got := around(m, "police", 2); !got["shop"] {
		t.Fatalf("radius 2: %v", got)
	}
}
