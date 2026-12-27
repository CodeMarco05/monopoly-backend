package engine

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// PhaseAuction is the phase in which players bid for a lot. Its data is
// Auction.
const PhaseAuction = "auction"

// Auction is the meta information of PhaseAuction.
type Auction struct {
	Lot        string      `json:"lot"`
	HighBid    int         `json:"high_bid"`
	HighBidder uuid.UUID   `json:"high_bidder"` // uuid.Nil before the first bid
	Passed     []uuid.UUID `json:"passed"`
}

// BidRange are the choices of the bid action.
type BidRange struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// Auctions lets all players bid for a lot.
func Auctions(r *Registry) {
	// canBid is true for players who are still in and not already leading.
	canBid := func(c *Context, p *Player) bool {
		a, err := auction(c)
		return err == nil && a.HighBidder != p.ID && !slices.Contains(a.Passed, p.ID)
	}
	r.Action(Action{
		Name:      "bid",
		Phase:     PhaseAuction,
		Available: canBid,
		Choices: func(c *Context, p *Player) any {
			a, _ := auction(c)
			return BidRange{Min: a.HighBid + 1, Max: p.Cash}
		},
		Apply: bid,
	})
	r.Action(Action{Name: "pass", Phase: PhaseAuction, Available: canBid, Apply: pass})
}

func startAuction(c *Context, lot string) error {
	c.Record(Entry{Type: LogAuctionStarted, Player: c.Players[c.Current].ID, Lot: lot})
	return c.PushPhase(PhaseAuction, Auction{Lot: lot, Passed: []uuid.UUID{}})
}

func bid(c *Context, p *Player, params json.RawMessage) error {
	in, err := decode[struct {
		Amount int `json:"amount"`
	}](params)
	if err != nil {
		return err
	}
	a, err := auction(c)
	if err != nil {
		return err
	}
	if in.Amount <= a.HighBid {
		return fmt.Errorf("%w: bid must be higher than %d", ErrInvalidMove, a.HighBid)
	}
	if in.Amount > p.Cash {
		return fmt.Errorf("%w: not enough cash", ErrInvalidMove)
	}
	a.HighBid, a.HighBidder = in.Amount, p.ID
	c.Record(Entry{Type: LogBid, Player: p.ID, Lot: a.Lot, Amount: in.Amount})
	return settle(c, a)
}

func pass(c *Context, p *Player, _ json.RawMessage) error {
	a, err := auction(c)
	if err != nil {
		return err
	}
	a.Passed = append(a.Passed, p.ID)
	c.Record(Entry{Type: LogPassed, Player: p.ID, Lot: a.Lot})
	return settle(c, a)
}

// settle ends the auction once nobody is left to outbid the leader, and
// otherwise stores the changed auction.
func settle(c *Context, a Auction) error {
	open := slices.ContainsFunc(c.Players, func(p Player) bool {
		return p.ID != a.HighBidder && !slices.Contains(a.Passed, p.ID)
	})
	if open {
		raw, err := json.Marshal(a)
		c.Phase().Data = raw
		return err
	}
	if winner := c.Player(a.HighBidder); winner != nil {
		winner.Cash -= a.HighBid
		winner.Lots = append(winner.Lots, a.Lot)
		winner.Count(StatPropertiesBought, 1)
		winner.Count(StatAuctionsWon, 1)
		c.Record(Entry{Type: LogAuctionWon, Player: winner.ID, Lot: a.Lot, Amount: a.HighBid})
	} else {
		c.Record(Entry{Type: LogAuctionUnsold, Player: c.Players[c.Current].ID, Lot: a.Lot})
	}
	c.PopPhase()
	return nil
}

func auction(c *Context) (Auction, error) {
	var a Auction
	err := json.Unmarshal(c.Phase().Data, &a)
	return a, err
}
