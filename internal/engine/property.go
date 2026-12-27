package engine

import (
	"encoding/json"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// PhaseOffer is active while a player decides about a property without an
// owner. Its data is Offer.
const PhaseOffer = "offer"

// Offer is the meta information of PhaseOffer.
type Offer struct {
	Lot   string `json:"lot"` // field ID
	Price int    `json:"price"`
}

// Properties lets players buy properties and collect rent.
func Properties(r *Registry) {
	On(r, landOnProperty)
	r.Factor(Factor{Name: "property_value", Weight: 2, Value: sumLots(func(i *PropertyInfo) int { return i.Price })})
	r.Factor(Factor{Name: "rent_power", Weight: 2, Value: sumLots(func(i *PropertyInfo) int { return i.Rent })})
	On(r, func(c *Context, e *Hazard) error {
		owner := c.Owner(e.Field.ID)
		if owner != nil && owner.ID != e.Player.ID {
			rent, err := rentFor(c, e.Player, owner, e.Field)
			if err != nil {
				return err
			}
			e.Costs = e.Costs || !rent.Waived
		}
		return nil
	})

	offer := func(c *Context) (o Offer, err error) {
		err = json.Unmarshal(c.Phase().Data, &o)
		return o, err
	}
	r.Action(Action{
		Name:  "buy",
		Phase: PhaseOffer,
		Available: func(c *Context, p *Player) bool {
			o, err := offer(c)
			return err == nil && c.IsTurn(p.ID) && p.Cash >= o.Price
		},
		Apply: func(c *Context, p *Player, _ json.RawMessage) error {
			o, err := offer(c)
			if err != nil {
				return err
			}
			p.Cash -= o.Price
			p.Lots = append(p.Lots, o.Lot)
			p.Count(StatPropertiesBought, 1)
			c.Record(Entry{Type: LogBought, Player: p.ID, Lot: o.Lot, Amount: o.Price})
			c.PopPhase()
			return nil
		},
	})
	// Declining to buy puts the lot up for auction.
	r.Action(Action{
		Name:  "start_auction",
		Phase: PhaseOffer,
		Available: func(c *Context, p *Player) bool {
			return c.IsTurn(p.ID) && c.Board.Settings.AuctionsEnabled
		},
		Apply: func(c *Context, _ *Player, _ json.RawMessage) error {
			o, err := offer(c)
			if err != nil {
				return err
			}
			c.PopPhase()
			return startAuction(c, o.Lot)
		},
	})
	// Without auctions the lot just stays free.
	r.Action(Action{
		Name:  "skip",
		Phase: PhaseOffer,
		Available: func(c *Context, p *Player) bool {
			return c.IsTurn(p.ID) && !c.Board.Settings.AuctionsEnabled
		},
		Apply: func(c *Context, p *Player, _ json.RawMessage) error {
			o, err := offer(c)
			if err != nil {
				return err
			}
			c.Record(Entry{Type: LogSkipped, Player: p.ID, Lot: o.Lot})
			c.PopPhase()
			return nil
		},
	})
}

func landOnProperty(c *Context, e *Landed) error {
	if e.Field.Type != board.TypeProperty {
		return nil
	}
	var property board.Property
	if err := json.Unmarshal(e.Field.Props, &property); err != nil {
		return err
	}
	owner := c.Owner(e.Field.ID)
	if owner == nil {
		price := &Pricing{Field: e.Field, Price: property.Price}
		if err := Emit(c, price); err != nil {
			return err
		}
		return c.PushPhase(PhaseOffer, Offer{Lot: e.Field.ID, Price: price.Price})
	}
	if owner == e.Player {
		return nil
	}
	rent, err := rentFor(c, e.Player, owner, e.Field)
	if err != nil {
		return err
	}
	if !rent.Waived {
		rent.Payer.Cash -= rent.Amount
		rent.Owner.Cash += rent.Amount
		rent.Payer.Count(StatRentPaid, rent.Amount)
		rent.Owner.Count(StatRentCollected, rent.Amount)
		c.Record(Entry{Type: LogPaidRent, Player: rent.Payer.ID, Other: &rent.Owner.ID, Lot: e.Field.ID, Amount: rent.Amount})
	}
	return nil
}

// rentFor works out the rent of a property with all rules applied. payer
// is nil if nobody is paying yet.
func rentFor(c *Context, payer, owner *Player, f board.Field) (*RentDue, error) {
	var property board.Property
	if err := json.Unmarshal(f.Props, &property); err != nil {
		return nil, err
	}
	rent := &RentDue{Payer: payer, Owner: owner, Field: f, Amount: property.Rent}
	if err := Emit(c, rent); err != nil {
		return nil, err
	}
	rent.Amount = rent.Amount * c.Board.Settings.RentPercent / 100
	return rent, nil
}

// sumLots adds up a value over all properties of a player.
func sumLots(value func(*PropertyInfo) int) func(*Context, *Player) (int, error) {
	return func(c *Context, p *Player) (int, error) {
		total := 0
		for _, lot := range p.Lots {
			field, ok := c.Board.Field(lot)
			if !ok {
				continue
			}
			info := c.described[lot]
			if info == nil {
				var err error
				if info, err = describeProperty(c, field); err != nil {
					return 0, err
				}
				if c.described != nil {
					c.described[lot] = info
				}
			}
			total += value(info)
		}
		return total, nil
	}
}
