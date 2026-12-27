package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// Errors returned by Apply. Check them with errors.Is.
var (
	ErrNotAvailable = errors.New("action is not available")
	ErrInvalidMove  = errors.New("invalid move")
)

// Context is what rules work on: the state, which they may change, and
// the map and dice, which are fixed.
type Context struct {
	*State
	Board board.Map
	Dice  func(count, sides int) []int

	engine *Engine
	// described caches properties while the ranking is computed.
	described map[string]*PropertyInfo
}

// Allowed reports whether no rule forbids the player this action.
func (c *Context) Allowed(p *Player, action string) bool {
	for _, guard := range c.engine.guards {
		if !guard(c, p, action) {
			return false
		}
	}
	return true
}

// Rule reports whether the map turns on the optional rule with this name,
// and reads its settings into v.
func (c *Context) Rule(name string, v any) bool {
	raw, ok := c.Board.Settings.Rules[name]
	return ok && json.Unmarshal(raw, v) == nil
}

// Option is something a player can do right now.
type Option struct {
	Name string `json:"name"`
	// Choices describes the accepted parameters, so a client can offer
	// them. It is nil for actions without parameters.
	Choices any `json:"choices,omitempty"`
}

// Engine runs a set of modules.
type Engine struct {
	// Dice rolls the dice. Tests can replace it.
	Dice func(count, sides int) []int
	registry
}

// New returns an engine with the rules of the given modules. Hooks run in
// the order of the modules. It panics on a duplicate action.
func New(modules ...Module) *Engine {
	e := &Engine{Dice: rollDice, registry: newRegistry()}
	for _, m := range modules {
		m(&Registry{&e.registry})
	}
	return e
}

func rollDice(count, sides int) []int {
	dice := make([]int, count)
	for i := range dice {
		dice[i] = rand.IntN(sides) + 1
	}
	return dice
}

// Options returns what the player can do now.
func (e *Engine) Options(m board.Map, s State, playerID uuid.UUID) []Option {
	options := []Option{}
	c := &Context{State: &s, Board: m, Dice: e.Dice, engine: e}
	p := s.Player(playerID)
	if p == nil {
		return options
	}
	for _, a := range e.actions {
		if !e.usable(c, p, a) {
			continue
		}
		option := Option{Name: a.Name}
		if a.Choices != nil {
			option.Choices = a.Choices(c, p)
		}
		options = append(options, option)
	}
	return options
}

// NewState returns the first state of a game, with its ranking.
func (e *Engine) NewState(m board.Map, ids []uuid.UUID) (State, error) {
	s := NewState(m, ids)
	c := &Context{State: &s, Board: m, Dice: e.Dice, engine: e}
	standings, err := c.standings()
	s.Standings = standings
	return s, err
}

// Apply performs an action and returns the new state. The given state is
// not changed, also not if a rule fails halfway.
func (e *Engine) Apply(m board.Map, s State, playerID uuid.UUID, name string, params json.RawMessage) (State, error) {
	next, err := clone(s)
	if err != nil {
		return State{}, err
	}
	next.Log = []Entry{} // only this move
	c := &Context{State: &next, Board: m, Dice: e.Dice, engine: e}
	p := next.Player(playerID)
	if p == nil {
		return State{}, ErrNotAvailable
	}
	for _, a := range e.actions {
		if a.Name == name && e.usable(c, p, a) {
			if err := a.Apply(c, p, params); err != nil {
				return State{}, err
			}
			if next.Standings, err = c.standings(); err != nil {
				return State{}, err
			}
			return next, nil
		}
	}
	return State{}, ErrNotAvailable
}

func (e *Engine) usable(c *Context, p *Player, a Action) bool {
	return (a.Phase == AnyPhase || a.Phase == c.Phase().Name) && c.Allowed(p, a.Name) && a.Available(c, p)
}

// decode reads the parameters of an action.
func decode[T any](params json.RawMessage) (T, error) {
	var v T
	if err := json.Unmarshal(params, &v); err != nil {
		return v, fmt.Errorf("%w: bad parameters", ErrInvalidMove)
	}
	return v, nil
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
