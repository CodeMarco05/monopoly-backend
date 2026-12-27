// Package engine holds the game state and decides what players can do.
// It knows nothing about HTTP or the database.
package engine

import (
	"encoding/json"
	"slices"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// State is the complete state of a running game. It is saved as JSON.
type State struct {
	Turn    int      `json:"turn"`    // counts up from 1
	Current int      `json:"current"` // index into Players of whose turn it is
	Players []Player `json:"players"` // in seat order
	// Phases is a stack. The last one is active. An interruption like an
	// auction is pushed on top and popped when it is over.
	Phases []Phase `json:"phases"`
	// Log lists what happened in the latest move, in order.
	Log []Entry `json:"log"`
	// Standings is the ranking after the latest move, best first.
	Standings []Standing `json:"standings"`
	Rolled    bool       `json:"rolled"`    // the current player has rolled
	LastRoll  []int      `json:"last_roll"` // the dice of the latest roll
	// Data holds what modules need to remember, by key. See Load and Store.
	Data map[string]json.RawMessage `json:"data"`
}

// Phase is a step of the game together with its meta information.
type Phase struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data,omitempty"`
}

// Player is the in-game state of one user.
type Player struct {
	ID       uuid.UUID `json:"id"`
	Cash     int       `json:"cash"`
	Position string    `json:"position"` // field ID
	Lots     []string  `json:"lots"`     // field IDs
	Statuses []Status  `json:"statuses"`
	// Stats counts what the player did in this game. See Count.
	Stats map[string]int `json:"stats"`
	// Cooldowns says how many of their own turns the player still has to
	// end before something can be used again. See Cooldown.
	Cooldowns map[string]int `json:"cooldowns"`
}

// Status is a condition a player is in, like being in prison, together
// with its meta information. A player can have several.
type Status struct {
	Name      string          `json:"name"`
	SinceTurn int             `json:"since_turn"`
	Data      json.RawMessage `json:"data,omitempty"`
}

// NewState returns the first state of a game on a map. ids are in seat
// order.
func NewState(m board.Map, ids []uuid.UUID) State {
	players := make([]Player, len(ids))
	for i, id := range ids {
		players[i] = Player{
			ID: id, Cash: m.Settings.StartCash, Position: m.Start,
			Lots: []string{}, Statuses: []Status{}, Stats: map[string]int{}, Cooldowns: map[string]int{},
		}
	}
	return State{Turn: 1, Players: players, Phases: []Phase{{Name: PhaseTurn}}, LastRoll: []int{}, Log: []Entry{}, Data: map[string]json.RawMessage{}}
}

// Phase returns the active phase.
func (s *State) Phase() *Phase {
	if len(s.Phases) == 0 {
		return &Phase{}
	}
	return &s.Phases[len(s.Phases)-1]
}

// PushPhase interrupts the active phase with a new one.
func (s *State) PushPhase(name string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	s.Phases = append(s.Phases, Phase{Name: name, Data: raw})
	return nil
}

// PopPhase ends the active phase and returns to the one below.
func (s *State) PopPhase() {
	s.Phases = s.Phases[:len(s.Phases)-1]
}

// Player returns the player with the given ID, or nil.
func (s *State) Player(id uuid.UUID) *Player {
	for i := range s.Players {
		if s.Players[i].ID == id {
			return &s.Players[i]
		}
	}
	return nil
}

// Load reads module data into v. Without data v is left as it is.
func (s *State) Load(key string, v any) error {
	raw, ok := s.Data[key]
	if !ok {
		return nil
	}
	return json.Unmarshal(raw, v)
}

// Store saves module data.
func (s *State) Store(key string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if s.Data == nil {
		s.Data = map[string]json.RawMessage{}
	}
	s.Data[key] = raw
	return nil
}

// Owner returns the player who owns a lot, or nil.
func (s *State) Owner(lot string) *Player {
	for i := range s.Players {
		if slices.Contains(s.Players[i].Lots, lot) {
			return &s.Players[i]
		}
	}
	return nil
}

// IsTurn reports whether it is this player's turn.
func (s *State) IsTurn(id uuid.UUID) bool {
	return s.Current < len(s.Players) && s.Players[s.Current].ID == id
}

// Status returns the player's status with this name, or nil.
func (p *Player) Status(name string) *Status {
	for i := range p.Statuses {
		if p.Statuses[i].Name == name {
			return &p.Statuses[i]
		}
	}
	return nil
}

// SetStatus adds a status, replacing one with the same name.
func (p *Player) SetStatus(name string, turn int, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	p.RemoveStatus(name)
	p.Statuses = append(p.Statuses, Status{Name: name, SinceTurn: turn, Data: raw})
	return nil
}

// RemoveStatus removes the status with this name, if present.
func (p *Player) RemoveStatus(name string) {
	p.Statuses = slices.DeleteFunc(p.Statuses, func(s Status) bool { return s.Name == name })
}

// Cooldown blocks something for the rest of this turn and the player's next
// turns.
func (p *Player) Cooldown(name string, turns int) {
	if turns <= 0 {
		return
	}
	if p.Cooldowns == nil {
		p.Cooldowns = map[string]int{}
	}
	p.Cooldowns[name] = turns + 1
}

// coolDown counts the cooldowns down at the end of the player's turn.
func (p *Player) coolDown() {
	for name := range p.Cooldowns {
		if p.Cooldowns[name]--; p.Cooldowns[name] <= 0 {
			delete(p.Cooldowns, name)
		}
	}
}
