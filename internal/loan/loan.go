// Package loan calculates the cost of loans.
package loan

import (
	"errors"
	"fmt"
)

// Limits of a loan.
const (
	MaxAmount = 1_000_000_000
	MaxRounds = 100
)

// Terms are the interest rules: a base rate plus a rate for every round,
// both in percent of the amount.
type Terms struct {
	BasePercent     int
	PerRoundPercent int
	DiscountPercent int // taken off the interest, 0 to 100
}

// DefaultTerms are placeholders until the real terms are defined.
var DefaultTerms = Terms{BasePercent: 5, PerRoundPercent: 1}

// ErrInvalid reports a loan request outside the limits.
var ErrInvalid = errors.New("invalid loan")

// Quote is what a loan would cost.
type Quote struct {
	Amount          int   `json:"amount"`
	Rounds          int   `json:"rounds"`
	InterestRate    int   `json:"interest_rate"`    // for the whole term, in basis points
	DiscountPercent int   `json:"discount_percent"` // already applied
	Interest        int   `json:"interest"`
	Total           int   `json:"total"`
	Payments        []int `json:"payments"` // one per round, adding up to Total
}

// Calculate returns the quote for paying back amount over a number of
// rounds. Interest is rounded up.
func Calculate(amount, rounds int, terms Terms) (Quote, error) {
	if amount < 1 || amount > MaxAmount {
		return Quote{}, fmt.Errorf("%w: amount must be 1 to %d", ErrInvalid, MaxAmount)
	}
	if rounds < 1 || rounds > MaxRounds {
		return Quote{}, fmt.Errorf("%w: rounds must be 1 to %d", ErrInvalid, MaxRounds)
	}

	rate := 100 * (terms.BasePercent + terms.PerRoundPercent*rounds) // basis points
	rate = rate * (100 - terms.DiscountPercent) / 100
	interest := int((int64(amount)*int64(rate) + 9999) / 10000)
	total := amount + interest

	payments := make([]int, rounds)
	for i := range payments {
		payments[i] = total / rounds
		if i < total%rounds {
			payments[i]++
		}
	}
	return Quote{
		Amount: amount, Rounds: rounds, InterestRate: rate, DiscountPercent: terms.DiscountPercent,
		Interest: interest, Total: total, Payments: payments,
	}, nil
}
