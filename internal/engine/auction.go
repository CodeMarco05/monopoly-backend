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

func auctionActions() []Action {
	// canBid is true for players who are still in and not already leading.
	canBid := func(s *State, p *Player) bool {
		a, err := auction(s)
		return err == nil && a.HighBidder != p.ID && !slices.Contains(a.Passed, p.ID)
	}

	return []Action{
		{
			// TODO: the lot has to come from the board once there is one.
			Name:  "start_auction",
			Phase: PhaseTurn,
			Available: func(s *State, p *Player) bool {
				return s.IsTurn(p.ID) && p.Status(StatusPrison) == nil
			},
			Apply: startAuction,
		},
		{Name: "bid", Phase: PhaseAuction, Available: canBid, Apply: bid},
		{Name: "pass", Phase: PhaseAuction, Available: canBid, Apply: pass},
	}
}

func startAuction(s *State, _ *Player, params json.RawMessage) error {
	var in struct {
		Lot string `json:"lot"`
	}
	if err := json.Unmarshal(params, &in); err != nil || in.Lot == "" {
		return fmt.Errorf("%w: lot is required", ErrInvalidMove)
	}
	for _, p := range s.Players {
		if slices.Contains(p.Lots, in.Lot) {
			return fmt.Errorf("%w: lot already has an owner", ErrInvalidMove)
		}
	}
	return s.PushPhase(PhaseAuction, Auction{Lot: in.Lot, Passed: []uuid.UUID{}})
}

func bid(s *State, p *Player, params json.RawMessage) error {
	var in struct {
		Amount int `json:"amount"`
	}
	a, err := auction(s)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(params, &in); err != nil || in.Amount <= a.HighBid {
		return fmt.Errorf("%w: bid must be higher than %d", ErrInvalidMove, a.HighBid)
	}
	if in.Amount > p.Cash {
		return fmt.Errorf("%w: not enough cash", ErrInvalidMove)
	}
	a.HighBid, a.HighBidder = in.Amount, p.ID
	return settle(s, a)
}

func pass(s *State, p *Player, _ json.RawMessage) error {
	a, err := auction(s)
	if err != nil {
		return err
	}
	a.Passed = append(a.Passed, p.ID)
	return settle(s, a)
}

// settle ends the auction once nobody is left to outbid the leader, and
// otherwise stores the changed auction.
func settle(s *State, a Auction) error {
	open := slices.ContainsFunc(s.Players, func(p Player) bool {
		return p.ID != a.HighBidder && !slices.Contains(a.Passed, p.ID)
	})
	if open {
		raw, err := json.Marshal(a)
		s.Phase().Data = raw
		return err
	}
	if winner := s.Player(a.HighBidder); winner != nil {
		winner.Cash -= a.HighBid
		winner.Lots = append(winner.Lots, a.Lot)
	}
	s.PopPhase()
	return nil
}

func auction(s *State) (Auction, error) {
	var a Auction
	err := json.Unmarshal(s.Phase().Data, &a)
	return a, err
}
