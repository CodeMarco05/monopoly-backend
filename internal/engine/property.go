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
			c.PopPhase()
			return nil
		},
	})
	// Declining to buy puts the lot up for auction.
	r.Action(Action{
		Name:      "start_auction",
		Phase:     PhaseOffer,
		Available: func(c *Context, p *Player) bool { return c.IsTurn(p.ID) },
		Apply: func(c *Context, _ *Player, _ json.RawMessage) error {
			o, err := offer(c)
			if err != nil {
				return err
			}
			c.PopPhase()
			return startAuction(c, o.Lot)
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
		return c.PushPhase(PhaseOffer, Offer{Lot: e.Field.ID, Price: property.Price})
	}
	if owner == e.Player {
		return nil
	}
	rent := &RentDue{Payer: e.Player, Owner: owner, Field: e.Field, Amount: property.Rent}
	if err := Emit(c, rent); err != nil {
		return err
	}
	if !rent.Waived {
		rent.Payer.Cash -= rent.Amount
		rent.Owner.Cash += rent.Amount
	}
	return nil
}
