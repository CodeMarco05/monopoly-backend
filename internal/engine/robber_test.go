package engine

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestRobber(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	tests := []struct {
		name    string
		dice    []int // chance, then the picks
		outcome string
		lots    int // lots of the thief afterwards
		houses  int
	}{
		{"fails", []int{31}, RobberyFailed, 0, 2},
		{"steals", []int{30, 1, 1}, RobberyStoleLot, 1, 2},
		{"destroys", []int{1, 2, 1}, RobberyDestroyedHouse, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newGame(t, a, b)
			g.s.Player(b).Lots = []string{"shop"}
			if err := g.s.Store(keyHouses, map[string]int{"shop": 2}); err != nil {
				t.Fatal(err)
			}
			g.options(a, "roll") // off by default
			g.m.Settings.RobberEnabled = true
			// b has an open offer about the lot.
			g.do(b, "propose_trade", fmt.Sprintf(`{"to":%q,"give":{"lots":["shop"]}}`, a))

			rolls(g, tt.dice...)
			g.do(a, "buy_robber", "")

			var got Robbery
			if err := g.s.Load(keyRobbery, &got); err != nil {
				t.Fatal(err)
			}
			houses, err := Houses(&g.s)
			if err != nil {
				t.Fatal(err)
			}
			thief := g.s.Player(a)
			if got.Outcome != tt.outcome || len(thief.Lots) != tt.lots || houses["shop"] != tt.houses || thief.Cash != 1300 {
				t.Fatalf("robbery %+v, thief %+v, houses %v", got, thief, houses)
			}
			trades, err := OpenTrades(&g.s)
			if err != nil {
				t.Fatal(err)
			}
			if stolen := tt.outcome == RobberyStoleLot; stolen != (len(trades.Open) == 0) {
				t.Fatalf("open trades: %+v", trades.Open)
			}
			if offers(g, a, "buy_robber") {
				t.Fatal("robber offered twice in a turn")
			}
		})
	}
}
