package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"
)

func TestTrade(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	g := newGame(t, a, b, c)
	g.s.Player(a).Lots = []string{"shop"}
	offer := func(to uuid.UUID, give, take string) string {
		return fmt.Sprintf(`{"to":%q,"give":%s,"take":%s}`, to, give, take)
	}
	fails := func(id uuid.UUID, action, params string, want error) {
		t.Helper()
		if _, err := g.e.Apply(g.m, g.s, id, action, json.RawMessage(params)); !errors.Is(err, want) {
			t.Fatalf("%s %s: got %v, want %v", action, params, err, want)
		}
	}

	for _, bad := range []string{
		offer(b, `{}`, `{}`),
		offer(a, `{"money":1}`, `{}`),
		offer(b, `{"money":-5}`, `{}`),
		offer(b, `{"money":9999}`, `{}`),
		offer(b, `{}`, `{"lots":["shop"]}`),
		offer(b, `{"lots":["shop","shop"]}`, `{}`),
	} {
		fails(a, "propose_trade", bad, ErrInvalidMove)
	}

	// b may propose although it is a's turn.
	g.do(b, "propose_trade", offer(a, `{"money":300}`, `{"lots":["shop"]}`))
	g.do(a, "propose_trade", offer(c, `{"lots":["shop"]}`, `{"money":50}`))
	fails(c, "accept_trade", `{"id":1}`, ErrInvalidMove) // meant for a
	g.do(a, "accept_trade", `{"id":1}`)

	if pa, pb := g.s.Player(a), g.s.Player(b); pa.Cash != 1800 || pb.Cash != 1200 || !slices.Equal(pb.Lots, []string{"shop"}) || len(pa.Lots) != 0 {
		t.Fatalf("unexpected players: %+v %+v", pa, pb)
	}
	// The offer of the lot that a no longer owns is gone.
	fails(c, "accept_trade", `{"id":2}`, ErrNotAvailable)

	g.do(c, "propose_trade", offer(a, `{"money":10}`, `{}`))
	g.do(a, "reject_trade", `{"id":3}`)
	g.do(c, "propose_trade", offer(a, `{"money":10}`, `{}`))
	g.do(c, "cancel_trade", `{"id":4}`)
	if trades, err := OpenTrades(&g.s); err != nil || len(trades.Open) != 0 {
		t.Fatalf("open trades: %+v %v", trades, err)
	}
}

// A leading bid cannot be traded away before the auction ends.
func TestTradeKeepsBid(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)
	toShop(g, a)
	g.do(a, "start_auction", "")
	g.do(a, "bid", `{"amount":1400}`)
	params := fmt.Sprintf(`{"to":%q,"give":{"money":200}}`, b)
	if _, err := g.e.Apply(g.m, g.s, a, "propose_trade", json.RawMessage(params)); !errors.Is(err, ErrInvalidMove) {
		t.Fatalf("got %v", err)
	}
	g.do(a, "propose_trade", fmt.Sprintf(`{"to":%q,"give":{"money":100}}`, b))
}
