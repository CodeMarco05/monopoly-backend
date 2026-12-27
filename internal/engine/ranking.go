package engine

import (
	"math"
	"slices"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// ruleRanking is the key in the settings' rules that changes factor
// weights, like {"ranking": {"cash": 2, "debt": 0}}.
const ruleRanking = "ranking"

// Factor is one measure of how well a player is doing. Modules add their
// own with Registry.Factor.
type Factor struct {
	Name string
	// Weight says how much the factor counts. A negative weight means more
	// is worse.
	Weight int
	Value  func(c *Context, p *Player) (int, error)
}

// How a player is doing compared to the average.
const (
	FormAhead  = "ahead"
	FormEven   = "even"
	FormBehind = "behind"
)

// formMargin is how far from the average score counts as ahead or behind.
const formMargin = 10

// Standing is the position of a player in the ranking.
type Standing struct {
	Player uuid.UUID `json:"player"`
	Rank   int       `json:"rank"`  // 1 is best, equal scores share a rank
	Score  int       `json:"score"` // 0 to 100
	Form   string    `json:"form"`
	// Values are the measured factors, for showing and for statistics.
	Values map[string]int `json:"values"`
	// Points is what each factor added to the score, or took from it.
	Points map[string]float64 `json:"points"`
}

// FactorWeight is how much a factor counts in a game.
type FactorWeight struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

// Factors lists the factors of the ranking with the weights of this map.
func (e *Engine) Factors(m board.Map) []FactorWeight {
	c := &Context{Board: m, engine: e}
	var changed map[string]int
	c.Rule(ruleRanking, &changed)

	list := make([]FactorWeight, len(e.factors))
	for i, f := range e.factors {
		list[i] = FactorWeight{Name: f.Name, Weight: f.Weight}
		if w, ok := changed[f.Name]; ok {
			list[i].Weight = w
		}
	}
	return list
}

// standings ranks all players, best first. Each factor is measured against
// the player who has the most of it.
func (c *Context) standings() ([]Standing, error) {
	c.described = map[string]*PropertyInfo{}
	defer func() { c.described = nil }()

	result := make([]Standing, len(c.Players))
	for i, p := range c.Players {
		result[i] = Standing{Player: p.ID, Values: map[string]int{}, Points: map[string]float64{}}
	}
	sums := make([]float64, len(c.Players))
	total := 0
	weights := c.engine.Factors(c.Board)
	// The points need the sum of the weights, which is only known at the end.
	parts := map[string][]float64{}
	for n, f := range c.engine.factors {
		weight := weights[n].Weight
		highest := 0
		for i := range c.Players {
			v, err := f.Value(c, &c.Players[i])
			if err != nil {
				return nil, err
			}
			result[i].Values[f.Name] = v
			highest = max(highest, v)
		}
		if highest == 0 || weight == 0 {
			continue
		}
		total += max(weight, 0)
		parts[f.Name] = make([]float64, len(result))
		for i := range result {
			parts[f.Name][i] = float64(weight) * float64(max(result[i].Values[f.Name], 0)) / float64(highest)
			sums[i] += parts[f.Name][i]
		}
	}

	average := 0.0
	for i := range result {
		if total > 0 {
			result[i].Score = min(max(int(math.Round(100*sums[i]/float64(total))), 0), 100)
			for name, part := range parts {
				result[i].Points[name] = math.Round(1000*part[i]/float64(total)) / 10
			}
		}
		average += float64(result[i].Score) / float64(len(result))
	}
	slices.SortStableFunc(result, func(a, b Standing) int { return b.Score - a.Score })
	for i := range result {
		s := &result[i]
		s.Rank = i + 1
		if i > 0 && s.Score == result[i-1].Score {
			s.Rank = result[i-1].Rank
		}
		switch {
		case float64(s.Score) > average+formMargin:
			s.Form = FormAhead
		case float64(s.Score) < average-formMargin:
			s.Form = FormBehind
		default:
			s.Form = FormEven
		}
	}
	return result, nil
}

// underdog is how far behind a player is: 0 for the leader, 100 for the
// last one.
func underdog(standings []Standing, id uuid.UUID) int {
	if len(standings) == 0 {
		return 0
	}
	best, worst := standings[0].Score, standings[len(standings)-1].Score
	i := slices.IndexFunc(standings, func(s Standing) bool { return s.Player == id })
	if i < 0 || best == worst {
		return 0
	}
	return 100 * (best - standings[i].Score) / (best - worst)
}
