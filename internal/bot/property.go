package bot

import "github.com/CodeMarco05/monopoly-backend/internal/engine"

// keep is the cushion for buying a lot: smaller for important lots.
func (b *brain) keep(lot string) int {
	if b.worth(b.Me, lot) >= b.price(lot)*170/100 {
		return b.reserve() / 4
	}
	return b.reserve()
}

func (b *brain) offeredLot() string {
	for _, p := range b.State.Phases {
		if p.Name == engine.PhaseOffer {
			var offer engine.Offer
			if decodeInto(p.Data, &offer) {
				return offer.Lot
			}
		}
	}
	return ""
}

// decideOffer buys a property or lets it go to auction.
func decideOffer(b *brain) (Move, bool) {
	lot := b.offeredLot()
	if lot == "" {
		return Move{}, false
	}
	price := b.field(lot).Property.Price
	if b.can("buy") && b.affords(price, b.keep(lot)) {
		return Move{Action: "buy"}, true
	}
	for _, action := range []string{"start_auction", "skip"} {
		if b.can(action) {
			return Move{Action: action}, true
		}
	}
	return Move{}, false
}

// bidInAuction raises in small steps up to what the lot is worth to the bot.
func bidInAuction(b *brain) (Move, bool) {
	choices, ok := b.option("bid")
	if !ok {
		return Move{}, false
	}
	var auction engine.Auction
	if !decodeInto(b.State.Phase().Data, &auction) {
		return Move{}, false
	}
	bids := choices.(engine.BidRange)
	limit := min(b.worth(b.Me, auction.Lot)*b.profile.Appetite/100, b.me.Cash-b.keep(auction.Lot))
	if bids.Min > min(limit, bids.Max) {
		return Move{Action: "pass"}, true
	}
	step := max(b.price(auction.Lot)/10, 1)
	return Move{Action: "bid", Params: map[string]int{"amount": min(bids.Min+step-1, limit, bids.Max)}}, true
}

// build puts a house where it adds the most rent for the money.
func build(b *brain) (Move, bool) {
	choices, ok := b.option("build")
	if !ok {
		return Move{}, false
	}
	best, bestGain := "", 0.0
	for _, lot := range choices.([]string) {
		p := b.field(lot).Property
		if p == nil || p.Houses >= len(p.HouseRents) || !b.affords(p.HouseCost, b.reserve()) {
			continue
		}
		gain := float64(p.HouseRents[p.Houses]-p.Rent) / float64(max(p.HouseCost, 1))
		if gain > bestGain {
			best, bestGain = lot, gain
		}
	}
	return Move{Action: "build", Params: map[string]string{"lot": best}}, best != ""
}
