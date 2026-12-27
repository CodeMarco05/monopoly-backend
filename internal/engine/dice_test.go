package engine

import (
	"testing"

	"github.com/google/uuid"
)

// rolls makes the dice show these numbers one after the other.
func rolls(g *game, numbers ...int) {
	g.e.Dice = func(int, int) []int {
		n := numbers[0]
		numbers = append(numbers[1:], n)
		return []int{n}
	}
}

func TestLuckyDice(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)
	g.options(a, "roll") // off by default
	g.m.Settings.LuckyDiceEnabled = true
	g.m.Settings.LuckyDicePrice = 70
	g.m.Settings.LuckyDiceRolls = 3
	g.options(a, "roll", "buy_lucky_dice")
	g.do(a, "buy_lucky_dice", "")
	g.options(a, "roll")

	rolls(g, 1, 3, 2)
	g.do(a, "roll", "")
	if p := g.s.Player(a); g.s.LastRoll[0] != 3 || p.Cash != 1430 {
		t.Fatalf("roll %v, cash %d", g.s.LastRoll, p.Cash)
	}
	g.do(a, "choose_direction", `{"direction":"north"}`)
	// Three steps lead over the shop back to the start.
	g.options(a, "end_turn")
}

func TestCheatDice(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	g := newGame(t, a, b)
	g.m.Settings.CheatDiceEnabled = true
	g.m.Settings.CheatDiceRolls = 2
	// b owns the shop. From the fork, 1 step reaches the shop or the police
	// field, both costly. 2 steps reach the start or the jail, both free.
	g.s.Player(b).Lots = []string{"shop"}
	g.s.Player(a).Position = "fork"
	g.do(a, "buy_cheat_dice", "")

	rolls(g, 1, 2)
	g.do(a, "roll", "")
	g.do(a, "choose_direction", `{"direction":"north"}`)
	if p := g.s.Player(a); g.s.LastRoll[0] != 2 || p.Position != "start" {
		t.Fatalf("roll %v, position %s", g.s.LastRoll, p.Position)
	}

	// The dice only last for this turn.
	g.do(a, "end_turn", "")
	if g.s.Player(a).Status(StatusSpecialDice) != nil {
		t.Fatal("still has special dice")
	}
}

func TestDiceCooldown(t *testing.T) {
	a := uuid.New()
	g := newGame(t, a)
	g.m.Settings.LuckyDiceEnabled, g.m.Settings.CheatDiceEnabled = true, true
	g.m.Settings.LuckyDiceCooldown = 2

	endTurn := func() {
		t.Helper()
		g.s.Rolled, g.s.Phases = true, []Phase{{Name: PhaseTurn}}
		g.do(a, "end_turn", "")
	}
	g.do(a, "buy_lucky_dice", "")
	// The turn of the purchase and the two after it are blocked.
	for left := 3; left > 0; left-- {
		if got := g.s.Player(a).Cooldowns["lucky_dice"]; got != left {
			t.Fatalf("cooldown %d, want %d", got, left)
		}
		if offers(g, a, "buy_lucky_dice") {
			t.Fatal("offered during the cooldown")
		}
		endTurn()
	}
	// Each kind has its own cooldown.
	if !offers(g, a, "buy_lucky_dice") || !offers(g, a, "buy_cheat_dice") || len(g.s.Player(a).Cooldowns) != 0 {
		t.Fatalf("still blocked: %v", g.s.Player(a).Cooldowns)
	}
}
