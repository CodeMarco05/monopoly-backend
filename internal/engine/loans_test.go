package engine

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestLoans(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)
	g.m.Settings.LoansEnabled = true
	g.m.Settings.LoanRankDiscountPercent = 0 // see ranking_test.go
	cash := func(want int) {
		t.Helper()
		if got := g.s.Player(a).Cash; got != want {
			t.Fatalf("cash %d, want %d", got, want)
		}
	}
	endTurn := func(id uuid.UUID) {
		t.Helper()
		g.s.Rolled = true
		g.do(id, "end_turn", "")
	}

	// b may borrow although it is a's turn, and a at any point.
	g.do(b, "take_loan", `{"amount":10,"rounds":1}`)
	g.do(a, "take_loan", `{"amount":1000,"rounds":3}`) // 8 %: 3 x 360
	cash(2500)
	endTurn(a)
	cash(2140)
	endTurn(b) // only their own turn costs them
	cash(2140)
	g.do(a, "repay_loan", `{"id":2}`)
	cash(1420)
	if loans, err := openLoans(&g.s); err != nil || len(loans.Open) != 0 {
		t.Fatalf("open loans: %+v %v", loans, err)
	}

	// With a limit, interest counts towards it.
	g.m.Settings.LoanMaxDebt = 500
	fails := func(params string) {
		t.Helper()
		if _, err := g.e.Apply(g.m, g.s, a, "take_loan", json.RawMessage(params)); !errors.Is(err, ErrInvalidMove) {
			t.Fatalf("%s: got %v", params, err)
		}
	}
	fails(`{"amount":480,"rounds":1}`)
	fails(`{"amount":0,"rounds":1}`)
	fails(`{"amount":10,"rounds":101}`)
	g.do(a, "take_loan", `{"amount":400,"rounds":2}`)

	// A negative balance does not block borrowing.
	g.m.Settings.LoanMaxDebt = 0
	g.s.Player(a).Cash = -50
	g.do(a, "take_loan", `{"amount":100,"rounds":2}`)
	cash(50)

	g.m.Settings.LoansEnabled = false
	if offers(g, a, "take_loan") {
		t.Fatal("loan offered although disabled")
	}
}
