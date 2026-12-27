package engine_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board/boardtest"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

// taxPot is a house rule written without touching the engine: a move that
// only exists if the map turns it on, with its own settings and data.
func taxPot(r *engine.Registry) {
	type config struct {
		Fee int `json:"fee"`
	}
	r.Action(engine.Action{
		Name:  "donate",
		Phase: engine.PhaseTurn,
		Available: func(c *engine.Context, p *engine.Player) bool {
			var cfg config
			return c.Rule("tax_pot", &cfg) && c.IsTurn(p.ID) && p.Cash >= cfg.Fee
		},
		Apply: func(c *engine.Context, p *engine.Player, _ json.RawMessage) error {
			var cfg config
			c.Rule("tax_pot", &cfg)
			pot := 0
			if err := c.Load("tax_pot", &pot); err != nil {
				return err
			}
			p.Cash -= cfg.Fee
			return c.Store("tax_pot", pot+cfg.Fee)
		},
	})
}

func TestNewModule(t *testing.T) {
	e := engine.New(append(engine.Rules(), taxPot)...)
	m := boardtest.Crossing()
	id := uuid.New()
	s := engine.NewState(m, []uuid.UUID{id, uuid.New()})

	if _, err := e.Apply(m, s, id, "donate", nil); err == nil {
		t.Fatal("rule must be off unless the map turns it on")
	}
	m.Settings.Rules = map[string]json.RawMessage{"tax_pot": json.RawMessage(`{"fee":25}`)}
	for range 2 {
		var err error
		if s, err = e.Apply(m, s, id, "donate", nil); err != nil {
			t.Fatal(err)
		}
	}
	pot := 0
	if err := s.Load("tax_pot", &pot); err != nil || pot != 50 {
		t.Fatalf("pot = %d, %v", pot, err)
	}
}
