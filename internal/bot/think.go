package bot

import (
	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

// describer applies the game's rules to show what fields are worth now.
var describer = engine.New(engine.Rules()...)

// brain is the bot's understanding of the current position.
type brain struct {
	View
	profile Profile
	me      *engine.Player
	fields  map[string]engine.FieldInfo
}

func newBrain(p Profile, v View) *brain {
	b := &brain{View: v, profile: p, fields: map[string]engine.FieldInfo{}}
	b.me = b.State.Player(v.Me)
	return b
}

// option returns the choices of an action, if it is possible now.
func (b *brain) option(name string) (any, bool) {
	for _, o := range b.Options {
		if o.Name == name {
			return o.Choices, true
		}
	}
	return nil, false
}

func (b *brain) can(name string) bool {
	_, ok := b.option(name)
	return ok
}

func (b *brain) field(id string) engine.FieldInfo {
	info, ok := b.fields[id]
	if !ok {
		info, _, _ = describer.Describe(b.Board, b.State, id)
		b.fields[id] = info
	}
	return info
}

func (b *brain) price(lot string) int {
	if p := b.field(lot).Property; p != nil {
		return p.BasePrice
	}
	return 0
}

func (b *brain) rent(lot string) int {
	if p := b.field(lot).Property; p != nil {
		return p.Rent
	}
	return 0
}

// group returns the other lots of a lot's group.
func (b *brain) group(lot string) []string {
	p := b.field(lot).Property
	if p == nil || p.Group == "" {
		return nil
	}
	var others []string
	for _, f := range b.Board.Fields {
		if f.ID != lot && f.Type == board.TypeProperty {
			if o := b.field(f.ID).Property; o != nil && o.Group == p.Group {
				others = append(others, f.ID)
			}
		}
	}
	return others
}

// held counts how many of the lots a player owns.
func (b *brain) held(player uuid.UUID, lots []string) int {
	n := 0
	for _, lot := range lots {
		if o := b.State.Owner(lot); o != nil && o.ID == player {
			n++
		}
	}
	return n
}

// completes reports whether the lot would give the player its whole group.
func (b *brain) completes(player uuid.UUID, lot string) bool {
	others := b.group(lot)
	return len(others) > 0 && b.held(player, others) == len(others)
}

// worth is what a lot is worth to a player, in money. Lots that complete a
// group, or keep a rival from completing one, are worth much more.
func (b *brain) worth(player uuid.UUID, lot string) int {
	percent := 100
	others := b.group(lot)
	if len(others) > 0 {
		switch {
		case b.completes(player, lot):
			percent = 200
		case b.held(player, others) > 0:
			percent = 140
		}
		for _, rival := range b.State.Players {
			if rival.ID != player && b.held(rival.ID, others) == len(others) {
				percent = max(percent, 170)
			}
		}
	}
	return b.price(lot) * percent / 100
}

// reserve is the cash the bot wants to keep: its habit, the worst rent it
// could run into and the next loan instalments.
func (b *brain) reserve() int {
	cushion := b.Board.Settings.StartCash * b.profile.Reserve / 100
	worst := 0
	for _, rival := range b.State.Players {
		if rival.ID == b.Me {
			continue
		}
		for _, lot := range rival.Lots {
			worst = max(worst, b.rent(lot))
		}
	}
	cushion = max(cushion, worst*b.profile.Reserve/20)
	var loans engine.Loans
	_ = b.State.Load("loans", &loans)
	for _, l := range loans.Open {
		if l.Player == b.Me && len(l.Payments) > 0 {
			cushion += l.Payments[0]
		}
	}
	return min(cushion, b.Board.Settings.StartCash)
}

// affords reports whether paying leaves the wanted cash.
func (b *brain) affords(amount, keep int) bool { return b.me.Cash-amount >= keep }

// landing is what ending a move on a field is worth to the bot.
func (b *brain) landing(id string) float64 {
	info := b.field(id)
	switch {
	case info.Type == board.TypeTax:
		return -float64(info.Tax)
	case info.Type == board.TypeGoToPrison:
		return -float64(max(b.Board.Settings.Bail, b.Board.Settings.StartBonus/2))
	case info.Property == nil:
		return 0
	case info.Property.OwnerID == nil:
		if !b.affords(info.Property.Price, b.reserve()/2) {
			return 0
		}
		return float64(b.worth(b.Me, id)) / 4 // a chance to buy
	case *info.Property.OwnerID == b.Me:
		return 0
	default:
		return -float64(info.Property.Rent)
	}
}

// diceOdds returns the chance of every total of the dice.
func (b *brain) diceOdds() []float64 {
	s := b.Board.Settings
	odds := []float64{1}
	for range s.DiceCount {
		next := make([]float64, len(odds)+s.DiceSides)
		for sum, p := range odds {
			for face := 1; face <= s.DiceSides; face++ {
				next[sum+face] += p / float64(s.DiceSides)
			}
		}
		odds = next
	}
	return odds
}

// walkValues returns, for every number of steps up to n, what a move of
// that length from a field is worth: the landing plus start bonuses on the
// way. At crossings all ways count the same.
func (b *brain) walkValues(from string, n int) []float64 {
	values := make([]float64, n+1)
	at := map[string]float64{from: 1}
	passed := 0.0
	for step := 1; step <= n; step++ {
		next := map[string]float64{}
		for id, p := range at {
			ways := b.Board.Next(id)
			for _, way := range ways {
				next[way.To] += p / float64(len(ways))
			}
		}
		at = next
		passed += at[b.Board.Start] * float64(b.Board.Settings.StartBonus)
		values[step] = passed
		for id, p := range at {
			values[step] += p * b.landing(id)
		}
	}
	return values
}
