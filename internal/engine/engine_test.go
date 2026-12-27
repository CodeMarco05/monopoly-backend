package engine

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

func TestAuction(t *testing.T) {
	e := New(Rules()...)
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	s := NewState([]uuid.UUID{a, b, c})

	do := func(id uuid.UUID, action, params string) {
		t.Helper()
		next, err := e.Apply(s, id, action, json.RawMessage(params))
		if err != nil {
			t.Fatalf("%s: %v", action, err)
		}
		s = next
	}
	options := func(id uuid.UUID, want ...string) {
		t.Helper()
		if got := e.Options(s, id); !slices.Equal(got, want) {
			t.Fatalf("got options %v, want %v", got, want)
		}
	}

	options(a, "end_turn", "start_auction")
	options(b)
	do(a, "start_auction", `{"lot":"harbor"}`)
	options(a, "bid", "pass")
	do(b, "bid", `{"amount":100}`)
	options(b)

	for _, params := range []string{`{"amount":100}`, `{"amount":9999}`, `{}`, ``} {
		if _, err := e.Apply(s, c, "bid", json.RawMessage(params)); !errors.Is(err, ErrInvalidMove) {
			t.Fatalf("bid %s: got %v", params, err)
		}
	}
	if _, err := e.Apply(s, a, "end_turn", nil); !errors.Is(err, ErrNotAvailable) {
		t.Fatalf("end_turn during auction: got %v", err)
	}

	do(a, "pass", "")
	do(c, "pass", "")
	if s.Phase().Name != PhaseTurn {
		t.Fatalf("auction did not end: %+v", s.Phases)
	}
	if winner := s.Player(b); winner.Cash != startCash-100 || !slices.Equal(winner.Lots, []string{"harbor"}) {
		t.Fatalf("unexpected winner: %+v", winner)
	}
}

func TestPrison(t *testing.T) {
	e := New(Rules()...)
	a, b := uuid.New(), uuid.New()
	s := NewState([]uuid.UUID{a, b})
	if err := s.Player(a).SetStatus(StatusPrison, s.Turn, Prison{Reason: "card", TurnsLeft: 2}); err != nil {
		t.Fatal(err)
	}

	if got := e.Options(s, a); !slices.Equal(got, []string{"end_turn", "pay_bail"}) {
		t.Fatalf("got options %v", got)
	}
	free, err := e.Apply(s, a, "pay_bail", nil)
	if err != nil {
		t.Fatal(err)
	}
	if free.Player(a).Status(StatusPrison) != nil || s.Player(a).Status(StatusPrison) == nil {
		t.Fatal("pay_bail must free the player and leave the old state alone")
	}

	// Without bail the player is free after two of their own turns.
	for i, id := range []uuid.UUID{a, b, a} {
		if s.Player(a).Status(StatusPrison) == nil {
			t.Fatalf("freed too early, before move %d", i)
		}
		if s, err = e.Apply(s, id, "end_turn", nil); err != nil {
			t.Fatal(err)
		}
	}
	if s.Player(a).Status(StatusPrison) != nil {
		t.Fatal("still in prison")
	}
}
