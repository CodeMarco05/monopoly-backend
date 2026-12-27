package bot

import "github.com/CodeMarco05/monopoly-backend/internal/engine"

// answerTrades accepts offers that are clearly good and rejects the rest.
func answerTrades(b *brain) (Move, bool) {
	if choices, ok := b.option("accept_trade"); ok {
		for _, t := range choices.([]engine.Trade) {
			if b.goodTrade(t) {
				return Move{Action: "accept_trade", Params: map[string]int{"id": t.ID}}, true
			}
		}
	}
	if choices, ok := b.option("reject_trade"); ok {
		offers := choices.([]engine.Trade)
		return Move{Action: "reject_trade", Params: map[string]int{"id": offers[0].ID}}, true
	}
	return Move{}, false
}

// goodTrade judges an offer made to the bot. Handing a rival a complete
// group counts heavily against it.
func (b *brain) goodTrade(t engine.Trade) bool {
	get, give := t.Give.Money, t.Take.Money
	for _, lot := range t.Give.Lots {
		get += b.worth(b.Me, lot)
	}
	for _, lot := range t.Take.Lots {
		give += b.worth(b.Me, lot)
		if b.completes(t.From, lot) {
			give += 2 * b.price(lot)
		}
	}
	return get-give > give*b.profile.TradeMargin/100 && b.affords(t.Take.Money, b.reserve()/2)
}

// offerTrade tries to buy the lot that is missing for a group.
func offerTrade(b *brain) (Move, bool) {
	choices, ok := b.option("propose_trade")
	if !ok || !b.State.IsTurn(b.Me) || b.State.Rolled {
		return Move{}, false
	}
	trades, err := engine.OpenTrades(&b.State)
	if err != nil {
		return Move{}, false
	}
	for _, t := range trades.Open {
		if t.From == b.Me {
			return Move{}, false // wait for the answer
		}
	}
	for _, partner := range choices.(engine.TradeChoices).Partners {
		for _, lot := range partner.Lots {
			asked, before := b.Memory.Asked[lot]
			if !b.completes(b.Me, lot) || before && b.State.Turn-asked < 5*len(b.State.Players) {
				continue
			}
			money := b.price(lot) * b.profile.Appetite / 100 * 17 / 10
			if !b.affords(money, b.reserve()) {
				continue
			}
			b.Memory.Asked[lot] = b.State.Turn
			return Move{Action: "propose_trade", Params: map[string]any{
				"to":   partner.ID,
				"give": engine.Side{Money: money},
				"take": engine.Side{Lots: []string{lot}},
			}}, true
		}
	}
	return Move{}, false
}

// hireRobber pays for a robber if the expected loot is worth more.
func hireRobber(b *brain) (Move, bool) {
	if !b.can("buy_robber") || !b.profile.Attacks {
		return Move{}, false
	}
	total, count := 0, 0
	for _, rival := range b.State.Players {
		if rival.ID != b.Me {
			for _, lot := range rival.Lots {
				total += b.worth(b.Me, lot)
				count++
			}
		}
	}
	s := b.Board.Settings
	worthIt := count > 0 && total/count*s.RobberSuccessPercent/100 > s.RobberPrice
	return Move{Action: "buy_robber"}, worthIt && b.affords(s.RobberPrice, b.reserve())
}

// attackRival attacks where the bot's rivals lose the most rent.
func attackRival(b *brain) (Move, bool) {
	choices, ok := b.option("buy_attack")
	if !ok || !b.profile.Attacks {
		return Move{}, false
	}
	a := choices.(engine.AttackChoices)
	best, bestScore := "", 0
	for _, target := range a.Lots {
		score := 0
		for lot := range b.neighbours(target, a.Radius) {
			p := b.field(lot).Property
			if p == nil || p.OwnerID == nil || p.Damage != nil {
				continue
			}
			if *p.OwnerID == b.Me {
				score -= p.Rent * a.Percent / 100 * len(b.State.Players)
			} else {
				score += p.Rent * a.Percent / 100
			}
		}
		if score > bestScore {
			best, bestScore = target, score
		}
	}
	turns := a.Turns
	if turns == 0 {
		turns = 40
	}
	// Rounds during the damage times the chance to land there.
	saved := bestScore * turns / len(b.State.Players) / 6
	ok = best != "" && saved > a.Price && b.affords(a.Price, b.reserve())
	return Move{Action: "buy_attack", Params: map[string]string{"lot": best}}, ok
}

// neighbours returns the fields within radius connections of a field.
func (b *brain) neighbours(id string, radius int) map[string]bool {
	found := map[string]bool{id: true}
	for range radius {
		var next []string
		for _, c := range b.Board.Connections {
			if found[c.From] {
				next = append(next, c.To)
			}
			if found[c.To] {
				next = append(next, c.From)
			}
		}
		for _, n := range next {
			found[n] = true
		}
	}
	return found
}
