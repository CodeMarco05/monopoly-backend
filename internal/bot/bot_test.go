package bot

import (
	"encoding/json"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

// table plays a game in memory. A seat without a profile plays "greedy":
// it buys and builds whenever it can and otherwise just carries on.
type table struct {
	t      *testing.T
	e      *engine.Engine
	m      board.Map
	s      engine.State
	seats  []*Profile
	memory []*Memory
	used   map[string]int
}

func newTable(t *testing.T, m board.Map, seed uint64, seats ...*Profile) *table {
	rng := rand.New(rand.NewPCG(seed, 99))
	e := engine.New(engine.Rules()...)
	e.Dice = func(count, sides int) []int {
		dice := make([]int, count)
		for i := range dice {
			dice[i] = rng.IntN(sides) + 1
		}
		return dice
	}
	ids := make([]uuid.UUID, len(seats))
	tb := &table{t: t, e: e, m: m, seats: seats, used: map[string]int{}}
	for i := range ids {
		ids[i] = uuid.NewSHA1(namespace, []byte{byte(i)})
		tb.memory = append(tb.memory, &Memory{Asked: map[string]int{}})
	}
	s, err := e.NewState(m, ids)
	if err != nil {
		t.Fatal(err)
	}
	tb.s = s
	return tb
}

func greedy(options []engine.Option) (Move, bool) {
	for _, name := range []string{"buy", "build", "roll", "end_turn", "pass", "skip", "start_auction", "reject_trade"} {
		for _, o := range options {
			if o.Name != name {
				continue
			}
			switch c := o.Choices.(type) {
			case []string:
				return Move{Action: name, Params: map[string]string{"lot": c[0]}}, true
			case []engine.Trade:
				return Move{Action: name, Params: map[string]int{"id": c[0].ID}}, true
			}
			return Move{Action: name}, true
		}
	}
	return Move{}, false
}

// play runs until the turn limit. The player on turn moves last.
func (tb *table) play(turns int) {
	tb.t.Helper()
	for moves := 0; tb.s.Turn <= turns; moves++ {
		if moves > turns*60 {
			tb.t.Fatalf("stuck in turn %d, phase %s", tb.s.Turn, tb.s.Phase().Name)
		}
		moved := false
		for offset := 1; offset <= len(tb.seats) && !moved; offset++ {
			i := (tb.s.Current + offset) % len(tb.seats)
			id := tb.s.Players[i].ID
			options := tb.e.Options(tb.m, tb.s, id)
			var move Move
			var ok bool
			if p := tb.seats[i]; p != nil {
				move, ok = Decide(*p, View{Board: tb.m, State: tb.s, Me: id, Options: options, Memory: tb.memory[i]})
			} else {
				move, ok = greedy(options)
			}
			if !ok {
				continue
			}
			raw, err := json.Marshal(move.Params)
			if err != nil {
				tb.t.Fatal(err)
			}
			next, err := tb.e.Apply(tb.m, tb.s, id, move.Action, raw)
			if err != nil {
				tb.t.Fatalf("turn %d: %s %s: %v", tb.s.Turn, move.Action, raw, err)
			}
			tb.s, moved = next, true
			tb.used[move.Action]++
		}
		if !moved {
			tb.t.Fatalf("nobody moves in turn %d, phase %s", tb.s.Turn, tb.s.Phase().Name)
		}
	}
}

func (tb *table) netWorth(i int) int {
	p := tb.s.Players[i]
	b := newBrain(Profile{}, View{Board: tb.m, State: tb.s, Me: p.ID, Memory: &Memory{}})
	total := p.Cash
	for _, lot := range p.Lots {
		info := b.field(lot).Property
		total += info.BasePrice + info.Houses*info.HouseCost
	}
	var loans engine.Loans
	_ = tb.s.Load("loans", &loans)
	for _, l := range loans.Open {
		if l.Player == p.ID {
			total -= l.Remaining()
		}
	}
	return total
}

func presets(t *testing.T) []board.Preset {
	all, err := board.Presets()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// Bots must handle every feature without an illegal or endless move.
func TestBotsPlayEverything(t *testing.T) {
	if testing.Short() {
		t.Skip("long simulation")
	}
	used := map[string]int{}
	for _, preset := range presets(t) {
		for _, auto := range []bool{true, false} {
			m := preset.Map
			s := &m.Settings
			s.AutoRoutes = auto
			s.LuckyDiceEnabled, s.CheatDiceEnabled, s.RobberEnabled, s.AttackEnabled = true, true, true, true
			s.LuckyDicePrice, s.CheatDicePrice, s.RobberPrice, s.AttackPrice = 10, 10, 30, 20
			tb := newTable(t, m, 7, &Profiles[0], &Profiles[1], &Profiles[2])
			tb.play(200)
			for action, n := range tb.used {
				used[action] += n
			}
		}
	}
	for _, action := range []string{"roll", "buy", "bid", "pass", "build", "buy_attack", "buy_robber", "take_loan"} {
		if used[action] == 0 {
			t.Errorf("no bot ever used %s", action)
		}
	}
	t.Log(used)
}

// A bot has to beat a player who just buys everything.
func TestBotsBeatGreedyPlay(t *testing.T) {
	if testing.Short() {
		t.Skip("long simulation")
	}
	const games = 60
	for _, p := range Profiles {
		wins := 0
		for seed := range uint64(games) {
			m := presets(t)[seed%3].Map
			// Swap seats so that moving first is no advantage.
			bot := int(seed/3) % 2
			seats := []*Profile{nil, nil}
			seats[bot] = &p
			tb := newTable(t, m, seed, seats...)
			tb.play(120)
			if tb.netWorth(bot) > tb.netWorth(1-bot) {
				wins++
			}
		}
		t.Logf("%s: ahead in %d of %d games", p.Key, wins, games)
		if wins <= games/2 {
			t.Errorf("%s is no better than greedy play: %d of %d", p.Key, wins, games)
		}
	}
}
