package engine

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// keyRoutes is the module data holding the routes per player and crossing.
const keyRoutes = "routes"

// Route is what happens when a player next passes a crossing.
type Route struct {
	// Next is the direction of the automatic rotation.
	Next string `json:"next"`
	// Override is a direction the player wants to pay for instead.
	Override string `json:"override,omitempty"`
}

// Routes maps players to crossings (field IDs) to their Route.
type Routes map[uuid.UUID]map[string]Route

// RouteChoice is one crossing in the choices of set_route.
type RouteChoice struct {
	Field string             `json:"field"`
	Route Route              `json:"route"`
	Ways  []board.Connection `json:"ways"`
	// CostPercent of the player's cash is charged for another direction.
	CostPercent int `json:"cost_percent"`
}

// Routing takes turns at crossings: a player goes the first way, the next
// time the second and so on. For a share of their cash they can pick
// another one in advance.
func Routing(r *Registry) {
	available := func(c *Context, p *Player) bool {
		return c.Board.Settings.AutoRoutes && c.IsTurn(p.ID) && !c.Rolled
	}

	r.Action(Action{
		Name:      "set_route",
		Phase:     PhaseTurn,
		Available: func(c *Context, p *Player) bool { return available(c, p) && len(routeChoices(c, p)) > 0 },
		Choices:   func(c *Context, p *Player) any { return routeChoices(c, p) },
		Apply: func(c *Context, p *Player, params json.RawMessage) error {
			in, err := decode[struct {
				Field     string `json:"field"`
				Direction string `json:"direction"`
			}](params)
			if err != nil {
				return err
			}
			ways := c.Board.Next(in.Field)
			if len(ways) < 2 || !slices.ContainsFunc(ways, func(w board.Connection) bool { return w.Direction == in.Direction }) {
				return fmt.Errorf("%w: choose a crossing and one of its directions", ErrInvalidMove)
			}
			return changeRoute(c, p.ID, in.Field, func(route *Route) {
				route.Override = in.Direction
				if route.Override == route.Next {
					route.Override = "" // that way is free anyway
				}
			})
		},
	})

	overridden := func(c *Context, p *Player) []string {
		var fields []string
		for _, choice := range routeChoices(c, p) {
			if choice.Route.Override != "" {
				fields = append(fields, choice.Field)
			}
		}
		return fields
	}
	r.Action(Action{
		Name:      "clear_route",
		Phase:     PhaseTurn,
		Available: func(c *Context, p *Player) bool { return available(c, p) && len(overridden(c, p)) > 0 },
		Choices:   func(c *Context, p *Player) any { return overridden(c, p) },
		Apply: func(c *Context, p *Player, params json.RawMessage) error {
			in, err := decode[struct {
				Field string `json:"field"`
			}](params)
			if err != nil {
				return err
			}
			if !slices.Contains(overridden(c, p), in.Field) {
				return fmt.Errorf("%w: nothing to clear there", ErrInvalidMove)
			}
			return changeRoute(c, p.ID, in.Field, func(route *Route) { route.Override = "" })
		},
	})
}

// LoadRoutes returns the routes stored in a state.
func LoadRoutes(s *State) (Routes, error) {
	routes := Routes{}
	err := s.Load(keyRoutes, &routes)
	return routes, err
}

// routeOf returns the player's route at a crossing, starting with the
// first way.
func routeOf(routes Routes, player uuid.UUID, field string, ways []board.Connection) Route {
	route := routes[player][field]
	if route.Next == "" {
		route.Next = ways[0].Direction
	}
	return route
}

func routeChoices(c *Context, p *Player) []RouteChoice {
	routes, err := LoadRoutes(c.State)
	if err != nil {
		return nil
	}
	var choices []RouteChoice
	for _, f := range c.Board.Fields {
		if ways := c.Board.Next(f.ID); len(ways) > 1 {
			choices = append(choices, RouteChoice{
				Field: f.ID, Route: routeOf(routes, p.ID, f.ID, ways), Ways: ways,
				CostPercent: c.Board.Settings.RouteChangePercent,
			})
		}
	}
	return choices
}

func changeRoute(c *Context, player uuid.UUID, field string, change func(*Route)) error {
	routes, err := LoadRoutes(c.State)
	if err != nil {
		return err
	}
	if routes[player] == nil {
		routes[player] = map[string]Route{}
	}
	route := routeOf(routes, player, field, c.Board.Next(field))
	change(&route)
	routes[player][field] = route
	return c.Store(keyRoutes, routes)
}

// takeRoute picks the way for a player passing a crossing. A paid detour
// leaves the rotation where it is.
func takeRoute(c *Context, p *Player, ways []board.Connection) (board.Connection, error) {
	field := p.Position
	var taken board.Connection
	entry := Entry{Type: LogRouteTaken, Player: p.ID, From: field, Kind: "auto"}

	err := changeRoute(c, p.ID, field, func(route *Route) {
		index := func(direction string) int {
			return max(slices.IndexFunc(ways, func(w board.Connection) bool { return w.Direction == direction }), 0)
		}
		if route.Override != "" && route.Override != route.Next {
			taken = ways[index(route.Override)]
			entry.Kind = "paid"
			entry.Amount = max(p.Cash, 0) * c.Board.Settings.RouteChangePercent / 100
		} else {
			i := index(route.Next)
			taken = ways[i]
			route.Next = ways[(i+1)%len(ways)].Direction
		}
		route.Override = ""
	})
	p.Cash -= entry.Amount
	entry.To = taken.To
	c.Record(entry)
	return taken, err
}
