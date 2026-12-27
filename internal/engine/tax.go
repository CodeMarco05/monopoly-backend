package engine

import (
	"encoding/json"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// Taxes charges players who land on a tax field.
func Taxes(r *Registry) {
	On(r, func(_ *Context, e *Landed) error {
		if e.Field.Type != board.TypeTax {
			return nil
		}
		var tax board.Tax
		if err := json.Unmarshal(e.Field.Props, &tax); err != nil {
			return err
		}
		e.Player.Cash -= tax.Amount
		return nil
	})
}
