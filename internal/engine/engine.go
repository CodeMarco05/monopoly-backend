package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// Errors returned by Apply. Check them with errors.Is.
var (
	ErrNotAvailable = errors.New("action is not available")
	ErrInvalidMove  = errors.New("invalid move")
)

// Action is something a player can do. To add a new option to the game,
// define an Action and add it to Rules.
type Action struct {
	Name  string
	Phase string // phase in which the action exists
	// Available reports whether this player may use the action now.
	// It must not change the state.
	Available func(s *State, p *Player) bool
	// Apply performs the action. params is what the client sent and has
	// to be validated.
	Apply func(s *State, p *Player, params json.RawMessage) error
}

// Engine knows all actions of a set of rules.
type Engine struct {
	actions []Action
}

// New returns an engine with the given actions. It panics if a phase has
// two actions of the same name.
func New(actions ...Action) *Engine {
	seen := map[[2]string]bool{}
	for _, a := range actions {
		key := [2]string{a.Phase, a.Name}
		if seen[key] {
			panic(fmt.Sprintf("engine: duplicate action %q in phase %q", a.Name, a.Phase))
		}
		seen[key] = true
	}
	return &Engine{actions: slices.Clone(actions)}
}

// Options returns the names of the actions the player can use now.
func (e *Engine) Options(s State, playerID uuid.UUID) []string {
	options := []string{}
	p := s.Player(playerID)
	if p == nil {
		return options
	}
	for _, a := range e.actions {
		if a.Phase == s.Phase().Name && a.Available(&s, p) {
			options = append(options, a.Name)
		}
	}
	return options
}

// Apply performs an action and returns the new state. The given state is
// not changed.
func (e *Engine) Apply(s State, playerID uuid.UUID, name string, params json.RawMessage) (State, error) {
	next, err := clone(s)
	if err != nil {
		return State{}, err
	}
	p := next.Player(playerID)
	if p == nil {
		return State{}, ErrNotAvailable
	}
	for _, a := range e.actions {
		if a.Name == name && a.Phase == next.Phase().Name && a.Available(&next, p) {
			if err := a.Apply(&next, p, params); err != nil {
				return State{}, err
			}
			return next, nil
		}
	}
	return State{}, ErrNotAvailable
}

func clone(s State) (State, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return State{}, err
	}
	var c State
	err = json.Unmarshal(raw, &c)
	return c, err
}
