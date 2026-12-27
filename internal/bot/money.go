package bot

import "github.com/CodeMarco05/monopoly-backend/internal/engine"

// coverDebt borrows when the bot is in the red at its own turn.
func coverDebt(b *brain) (Move, bool) {
	choices, ok := b.option("take_loan")
	if !ok || b.me.Cash >= 0 || !b.State.IsTurn(b.Me) {
		return Move{}, false
	}
	terms := choices.(engine.LoanChoices)
	rounds := min(b.profile.LoanRounds, terms.MaxRounds)
	amount := -b.me.Cash + b.reserve()/2
	if terms.MaxTotal != nil {
		percent := terms.BasePercent + terms.PerRoundPercent*rounds
		amount = min(amount, *terms.MaxTotal*100/(100+percent))
	}
	return Move{Action: "take_loan", Params: map[string]int{"amount": amount, "rounds": rounds}}, amount > 0
}

// repayLoans gets rid of debt once there is plenty of cash.
func repayLoans(b *brain) (Move, bool) {
	choices, ok := b.option("repay_loan")
	if !ok || !b.State.IsTurn(b.Me) {
		return Move{}, false
	}
	for _, l := range choices.([]engine.Loan) {
		if b.affords(l.Remaining(), 2*b.reserve()) {
			return Move{Action: "repay_loan", Params: map[string]int{"id": l.ID}}, true
		}
	}
	return Move{}, false
}
