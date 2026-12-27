package engine

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestRankingAndCheaperLoans(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	g := newGame(t, a, b, c)
	g.m.Settings.LoansEnabled = true
	g.s.Player(a).Lots = []string{"shop"}
	g.s.Player(c).Cash = 300

	quote := func(id uuid.UUID) (discount, total int) {
		t.Helper()
		q, err := g.e.LoanQuote(g.m, g.s, id, 1000, 3)
		if err != nil {
			t.Fatal(err)
		}
		return q.DiscountPercent, q.Total
	}
	// The leader pays 8 %, the last one half of that.
	if d, total := quote(a); d != 0 || total != 1080 {
		t.Fatalf("leader: %d %d", d, total)
	}
	if d, total := quote(c); d != 50 || total != 1040 {
		t.Fatalf("last: %d %d", d, total)
	}
	if d, _ := quote(b); d <= 0 || d >= 50 {
		t.Fatalf("middle: %d", d)
	}

	g.do(c, "take_loan", `{"amount":1000,"rounds":3}`)
	if l := g.s.Log[0]; l.Percent != 50 {
		t.Fatalf("log: %+v", l)
	}
	s := g.s.Standings
	if len(s) != 3 || s[0].Player != a || s[0].Rank != 1 || s[0].Form != FormAhead || s[2].Player != c || s[2].Form != FormBehind {
		t.Fatalf("standings: %+v", s)
	}
	if s[2].Values["debt"] != 1040 || s[0].Values["property_value"] != 100 {
		t.Fatalf("values: %+v", s)
	}

	// Weights can be changed per game.
	g.m.Settings.Rules = map[string]json.RawMessage{ruleRanking: json.RawMessage(`{"property_value":0,"rent_power":0,"debt":0}`)}
	g.s.Standings = nil // rank again
	// With cash only, c leads thanks to the loan and a is no longer ahead
	// because of the property.
	g.s.Player(a).Cash = 100
	if d, _ := quote(a); d != 50 {
		t.Fatalf("cash only: discount %d, want 50 for the last", d)
	}
}
