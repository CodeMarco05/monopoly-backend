package service

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

func TestSeedPresets(t *testing.T) {
	games, u := setup(t, 1)
	maps := NewMaps(games.db)
	// Seeding runs on every start.
	for range 2 {
		wantErr(t, maps.SeedPresets(t.Context()), nil)
	}
	list, err := maps.List(t.Context(), u[0])
	wantErr(t, err, nil)
	presets, err := board.Presets()
	wantErr(t, err, nil)
	if len(list) != len(presets) {
		t.Fatalf("got %d maps, want %d", len(list), len(presets))
	}
	for _, row := range list {
		m, err := maps.Get(t.Context(), row.ID, u[0])
		wantErr(t, err, nil)
		if len(m.Problems) > 0 {
			t.Errorf("%s: %v", m.Name, m.Problems)
		}
		_, err = games.Create(t.Context(), u[0], NewGame{Name: "g", MapID: row.ID})
		wantErr(t, err, nil)
		wantErr(t, maps.Delete(t.Context(), row.ID, u[0]), ErrNotFound)
	}
}

// Random play on every preset must never fail or leave nobody able to move.
func TestPresetsPlayable(t *testing.T) {
	if testing.Short() {
		t.Skip("long simulation")
	}
	presets, err := board.Presets()
	wantErr(t, err, nil)
	for _, p := range presets {
		for _, count := range []int{1, 3} {
			t.Run(fmt.Sprintf("%s with %d", p.Name, count), func(t *testing.T) {
				rng := rand.New(rand.NewPCG(1, 2))
				e := engine.New(engine.Rules()...)
				e.Dice = func(count, sides int) []int {
					dice := make([]int, count)
					for i := range dice {
						dice[i] = rng.IntN(sides) + 1
					}
					return dice
				}
				ids := make([]uuid.UUID, count)
				for i := range ids {
					ids[i] = uuid.New()
				}
				s := engine.NewState(p.Map, ids)
				visited := map[string]bool{}

				for move := range 10000 {
					type turn struct {
						id     uuid.UUID
						option engine.Option
					}
					var turns []turn
					for _, id := range ids {
						for _, o := range e.Options(p.Map, s, id) {
							turns = append(turns, turn{id, o})
						}
					}
					if len(turns) == 0 {
						t.Fatalf("move %d: nobody can do anything: %+v", move, s)
					}
					next := turns[rng.IntN(len(turns))]

					var params any
					switch choices := next.option.Choices.(type) {
					case []engine.RouteChoice:
						choice := choices[rng.IntN(len(choices))]
						params = map[string]string{"field": choice.Field, "direction": choice.Ways[rng.IntN(len(choice.Ways))].Direction}
					case engine.LoanChoices:
						params = map[string]int{"amount": 10, "rounds": 2}
					case []engine.Loan:
						params = map[string]int{"id": choices[rng.IntN(len(choices))].ID}
					case engine.TradeChoices:
						// Offer a lot or some money to someone.
						partner := choices.Partners[rng.IntN(len(choices.Partners))]
						give := engine.Side{Lots: choices.Lots[:min(1, len(choices.Lots))]}
						if len(give.Lots) == 0 {
							if choices.Cash < 1 {
								continue
							}
							give.Money = 1
						}
						params = map[string]any{"to": partner.ID, "give": give}
					case []engine.Trade:
						params = map[string]int{"id": choices[rng.IntN(len(choices))].ID}
					case []board.Connection:
						params = map[string]string{"direction": choices[rng.IntN(len(choices))].Direction}
					case []string:
						id := choices[rng.IntN(len(choices))]
						params = map[string]string{"lot": id, "field": id}
					case engine.BidRange:
						if choices.Min > choices.Max {
							continue // too poor to bid, so pick again
						}
						params = map[string]int{"amount": choices.Min}
					}
					raw, err := json.Marshal(params)
					wantErr(t, err, nil)
					s, err = e.Apply(p.Map, s, next.id, next.option.Name, raw)
					if err != nil {
						t.Fatalf("move %d, %s: %v", move, next.option.Name, err)
					}
					for _, player := range s.Players {
						visited[player.Position] = true
					}
				}
				var missed []string
				for _, f := range p.Map.Fields {
					// Players are moved away from go_to_prison right away.
					if !visited[f.ID] && f.Type != board.TypeGoToPrison {
						missed = append(missed, f.ID)
					}
				}
				slices.Sort(missed)
				if len(missed) > 0 {
					t.Errorf("never visited: %v", missed)
				}
			})
		}
	}
}
