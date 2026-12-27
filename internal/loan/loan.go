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

// PLACEHOLDER terms until the real ones are defined: 5 % plus 1 % per
// round. Rates are in basis points (100 = 1 %).
const (
	baseRate     = 500
	ratePerRound = 100
)

// ErrInvalid reports a loan request outside the limits.
var ErrInvalid = errors.New("invalid loan")

// Quote is what a loan would cost.
type Quote struct {
	Amount       int   `json:"amount"`
	Rounds       int   `json:"rounds"`
	InterestRate int   `json:"interest_rate"` // for the whole term, in basis points
	Interest     int   `json:"interest"`
	Total        int   `json:"total"`
	Payments     []int `json:"payments"` // one per round, adding up to Total
}

// Calculate returns the quote for paying back amount over a number of
// rounds. Interest is rounded up.
func Calculate(amount, rounds int) (Quote, error) {
	if amount < 1 || amount > MaxAmount {
		return Quote{}, fmt.Errorf("%w: amount must be 1 to %d", ErrInvalid, MaxAmount)
	}
	if rounds < 1 || rounds > MaxRounds {
		return Quote{}, fmt.Errorf("%w: rounds must be 1 to %d", ErrInvalid, MaxRounds)
	}

	rate := baseRate + ratePerRound*rounds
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
		Amount: amount, Rounds: rounds, InterestRate: rate,
		Interest: interest, Total: total, Payments: payments,
	}, nil
}
