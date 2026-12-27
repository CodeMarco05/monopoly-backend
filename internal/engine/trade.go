package engine

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

const (
	keyTrades = "trades"
	// maxOpenTrades limits the unanswered offers of one player.
	maxOpenTrades = 5
)

// Side is what one player hands over in a trade.
type Side struct {
	Money int      `json:"money"`
	Lots  []string `json:"lots"` // field IDs, houses on them go along
}

// Trade is an offer that waits for an answer.
type Trade struct {
	ID   int       `json:"id"`
	From uuid.UUID `json:"from"`
	To   uuid.UUID `json:"to"`
	Give Side      `json:"give"` // from From to To
	Take Side      `json:"take"` // from To to From
}

// Trades is the module data of Trading.
type Trades struct {
	LastID int     `json:"last_id"`
	Open   []Trade `json:"open"`
}

// TradeChoices says what a player can put into an offer.
type TradeChoices struct {
	Cash     int            `json:"cash"`
	Lots     []string       `json:"lots"`
	Partners []TradePartner `json:"partners"`
}

// TradePartner is another player and what they have.
type TradePartner struct {
	ID   uuid.UUID `json:"id"`
	Cash int       `json:"cash"`
	Lots []string  `json:"lots"`
}

// Trading lets players exchange money and lots at any time.
func Trading(r *Registry) {
	// Offers about a lot that was taken from its owner are void.
	On(r, func(c *Context, _ *LotChangedOwner) error {
		trades, err := OpenTrades(c.State)
		if err != nil {
			return err
		}
		trades.Open = slices.DeleteFunc(trades.Open, func(t Trade) bool { return !ownsLots(c, t) })
		return c.Store(keyTrades, trades)
	})

	r.Action(Action{
		Name:  "propose_trade",
		Phase: AnyPhase,
		Available: func(c *Context, p *Player) bool {
			return len(c.Players) > 1 && len(tradesWhere(c, func(t Trade) bool { return t.From == p.ID })) < maxOpenTrades
		},
		Choices: func(c *Context, p *Player) any {
			choices := TradeChoices{Cash: p.Cash, Lots: p.Lots, Partners: []TradePartner{}}
			for _, other := range c.Players {
				if other.ID != p.ID {
					choices.Partners = append(choices.Partners, TradePartner{ID: other.ID, Cash: other.Cash, Lots: other.Lots})
				}
			}
			return choices
		},
		Apply: proposeTrade,
	})

	// The three answers. Their choices are the offers they apply to.
	answer := func(name, logType string, offers func(c *Context, p *Player) []Trade, apply func(c *Context, trades *Trades, i int) error) {
		r.Action(Action{
			Name:      name,
			Phase:     AnyPhase,
			Available: func(c *Context, p *Player) bool { return len(offers(c, p)) > 0 },
			Choices:   func(c *Context, p *Player) any { return offers(c, p) },
			Apply: func(c *Context, p *Player, params json.RawMessage) error {
				in, err := decode[struct {
					ID int `json:"id"`
				}](params)
				if err != nil {
					return err
				}
				if !slices.ContainsFunc(offers(c, p), func(t Trade) bool { return t.ID == in.ID }) {
					return fmt.Errorf("%w: no such trade for you", ErrInvalidMove)
				}
				trades, err := OpenTrades(c.State)
				if err != nil {
					return err
				}
				i := slices.IndexFunc(trades.Open, func(t Trade) bool { return t.ID == in.ID })
				trade := trades.Open[i]
				other := trade.From
				if other == p.ID {
					other = trade.To
				}
				c.Record(Entry{Type: logType, Player: p.ID, Other: &other, Trade: &trade})
				return apply(c, &trades, i)
			},
		})
	}
	remove := func(c *Context, trades *Trades, i int) error {
		trades.Open = slices.Delete(trades.Open, i, i+1)
		return c.Store(keyTrades, trades)
	}
	answer("accept_trade", LogTradeAccepted, func(c *Context, p *Player) []Trade {
		return tradesWhere(c, func(t Trade) bool { return t.To == p.ID && checkTrade(c, t) == nil })
	}, func(c *Context, trades *Trades, i int) error {
		if err := swap(c, trades.Open[i]); err != nil {
			return err
		}
		trades.Open = slices.Delete(trades.Open, i, i+1)
		// Drop offers about lots that have changed hands.
		trades.Open = slices.DeleteFunc(trades.Open, func(t Trade) bool { return !ownsLots(c, t) })
		return c.Store(keyTrades, trades)
	})
	answer("reject_trade", LogTradeRejected, func(c *Context, p *Player) []Trade {
		return tradesWhere(c, func(t Trade) bool { return t.To == p.ID })
	}, remove)
	answer("cancel_trade", LogTradeCancelled, func(c *Context, p *Player) []Trade {
		return tradesWhere(c, func(t Trade) bool { return t.From == p.ID })
	}, remove)
}

// OpenTrades returns the offers that wait for an answer.
func OpenTrades(s *State) (Trades, error) {
	var trades Trades
	err := s.Load(keyTrades, &trades)
	return trades, err
}

func tradesWhere(c *Context, match func(Trade) bool) []Trade {
	trades, err := OpenTrades(c.State)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(trades.Open, func(t Trade) bool { return !match(t) })
}

func proposeTrade(c *Context, p *Player, params json.RawMessage) error {
	trade, err := decode[Trade](params)
	if err != nil {
		return err
	}
	trade.From = p.ID
	if trade.To == p.ID || c.Player(trade.To) == nil {
		return fmt.Errorf("%w: choose another player", ErrInvalidMove)
	}
	if trade.Give.Money == 0 && trade.Take.Money == 0 && len(trade.Give.Lots)+len(trade.Take.Lots) == 0 {
		return fmt.Errorf("%w: the trade is empty", ErrInvalidMove)
	}
	if err := checkTrade(c, trade); err != nil {
		return err
	}
	trades, err := OpenTrades(c.State)
	if err != nil {
		return err
	}
	trades.LastID++
	trade.ID = trades.LastID
	trades.Open = append(trades.Open, trade)
	c.Record(Entry{Type: LogTradeProposed, Player: p.ID, Other: &trade.To, Trade: &trade})
	return c.Store(keyTrades, trades)
}

// checkTrade reports why a trade cannot happen right now.
func checkTrade(c *Context, t Trade) error {
	from, to := c.Player(t.From), c.Player(t.To)
	if from == nil || to == nil {
		return fmt.Errorf("%w: unknown player", ErrInvalidMove)
	}
	for _, side := range []struct {
		owner *Player
		Side
	}{{from, t.Give}, {to, t.Take}} {
		if side.Money < 0 || side.Money > 0 && side.Money > spendable(c, side.owner) {
			return fmt.Errorf("%w: not enough cash", ErrInvalidMove)
		}
	}
	if !ownsLots(c, t) {
		return fmt.Errorf("%w: a lot is listed twice or not owned", ErrInvalidMove)
	}
	return nil
}

// ownsLots reports whether both sides still own the lots they hand over.
func ownsLots(c *Context, t Trade) bool {
	seen := map[string]bool{}
	for _, side := range []struct {
		owner uuid.UUID
		lots  []string
	}{{t.From, t.Give.Lots}, {t.To, t.Take.Lots}} {
		for _, lot := range side.lots {
			owner := c.Owner(lot)
			if seen[lot] || owner == nil || owner.ID != side.owner {
				return false
			}
			seen[lot] = true
		}
	}
	return true
}

// spendable is the cash a player may give away. A leading bid in a running
// auction stays reserved.
func spendable(c *Context, p *Player) int {
	for _, phase := range c.Phases {
		var a Auction
		if phase.Name == PhaseAuction && json.Unmarshal(phase.Data, &a) == nil && a.HighBidder == p.ID {
			return p.Cash - a.HighBid
		}
	}
	return p.Cash
}

func swap(c *Context, t Trade) error {
	if err := checkTrade(c, t); err != nil {
		return err
	}
	from, to := c.Player(t.From), c.Player(t.To)
	from.Cash += t.Take.Money - t.Give.Money
	to.Cash += t.Give.Money - t.Take.Money
	move := func(src, dst *Player, lots []string) {
		for _, lot := range lots {
			src.Lots = slices.DeleteFunc(src.Lots, func(l string) bool { return l == lot })
			dst.Lots = append(dst.Lots, lot)
		}
	}
	move(from, to, t.Give.Lots)
	move(to, from, t.Take.Lots)
	return nil
}
