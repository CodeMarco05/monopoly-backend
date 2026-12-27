package engine

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// Module is one self-contained rule or group of rules. It wires itself
// into the engine through the registry:
//
//   - Action adds a move a player can make.
//   - Guard forbids moves, also those of other modules.
//   - On reacts to events, or changes their outcome.
//   - Factor adds a measure to the ranking.
type Module func(r *Registry)

// AnyPhase marks an action that exists in every phase.
const AnyPhase = "*"

// Action is a move a player can make.
type Action struct {
	Name  string
	Phase string // phase in which the action exists
	// Available reports whether this player may use the action now.
	// It must not change the state.
	Available func(c *Context, p *Player) bool
	// Choices is optional and describes the accepted parameters.
	Choices func(c *Context, p *Player) any
	// Apply performs the action. params is what the client sent and has
	// to be validated.
	Apply func(c *Context, p *Player, params json.RawMessage) error
}

// Guard returns false to forbid a player an action.
type Guard func(c *Context, p *Player, action string) bool

// Registry is where modules add their rules.
type Registry struct{ r *registry }

type registry struct {
	actions []Action
	guards  []Guard
	factors []Factor
	hooks   map[reflect.Type][]any
}

func newRegistry() registry {
	return registry{hooks: map[reflect.Type][]any{}}
}

// Action adds a move.
func (r *Registry) Action(a Action) {
	for _, other := range r.r.actions {
		if other.Name == a.Name && other.Phase == a.Phase {
			panic(fmt.Sprintf("engine: duplicate action %q in phase %q", a.Name, a.Phase))
		}
	}
	r.r.actions = append(r.r.actions, a)
}

// Guard adds a restriction.
func (r *Registry) Guard(g Guard) {
	r.r.guards = append(r.r.guards, g)
}

// Factor adds a measure to the ranking.
func (r *Registry) Factor(f Factor) {
	for _, other := range r.r.factors {
		if other.Name == f.Name {
			panic(fmt.Sprintf("engine: duplicate ranking factor %q", f.Name))
		}
	}
	r.r.factors = append(r.r.factors, f)
}

// On runs hook whenever an event of type E is emitted. The hook may
// change the event and the state.
func On[E any](r *Registry, hook func(c *Context, event *E) error) {
	t := reflect.TypeFor[E]()
	r.r.hooks[t] = append(r.r.hooks[t], hook)
}

// Emit sends an event to all hooks for its type. Modules can define their
// own event types for others to hook into.
func Emit[E any](c *Context, event *E) error {
	for _, hook := range c.engine.hooks[reflect.TypeFor[E]()] {
		if err := hook.(func(*Context, *E) error)(c, event); err != nil {
			return err
		}
	}
	return nil
}
