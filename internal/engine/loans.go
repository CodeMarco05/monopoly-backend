package engine

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/loan"
)

const (
	keyLoans = "loans"
	// maxOpenLoans keeps the game state small.
	maxOpenLoans = 20
)

// Loan is money a player still has to pay back.
type Loan struct {
	ID     int       `json:"id"`
	Player uuid.UUID `json:"player"`
	Amount int       `json:"amount"` // what was borrowed
	// Discount is the share of the interest the borrower was spared.
	Discount int `json:"discount_percent"`
	// Payments are the instalments still due, one per own turn.
	Payments []int `json:"payments"`
}

// Remaining is what is left to pay.
func (l Loan) Remaining() int { return sum(l.Payments) }

// Loans is the module data of Banking.
type Loans struct {
	LastID int    `json:"last_id"`
	Open   []Loan `json:"open"`
}

// LoanChoices are the choices of take_loan.
type LoanChoices struct {
	BasePercent     int `json:"base_percent"`
	PerRoundPercent int `json:"per_round_percent"`
	MaxRounds       int `json:"max_rounds"`
	// DiscountPercent is taken off the interest because of the ranking.
	DiscountPercent int `json:"discount_percent"`
	// MaxTotal is how much more debt, with interest, is allowed. It is
	// null without a limit.
	MaxTotal *int `json:"max_total"`
}

// Banking lets players borrow from the bank at any time.
func Banking(r *Registry) {
	r.Factor(Factor{Name: "debt", Weight: -2, Value: func(c *Context, p *Player) (int, error) {
		loans, err := openLoans(c.State)
		return loans.debt(p.ID), err
	}})

	r.Action(Action{
		Name:  "take_loan",
		Phase: AnyPhase,
		Available: func(c *Context, p *Player) bool {
			loans, err := openLoans(c.State)
			if err != nil || !c.Board.Settings.LoansEnabled || len(loans.of(p.ID)) >= maxOpenLoans {
				return false
			}
			limit := c.Board.Settings.LoanMaxDebt
			return limit == 0 || loans.debt(p.ID) < limit
		},
		Choices: func(c *Context, p *Player) any {
			s := c.Board.Settings
			choices := LoanChoices{BasePercent: s.LoanBasePercent, PerRoundPercent: s.LoanRoundPercent, MaxRounds: loan.MaxRounds}
			if terms, err := loanTerms(c, p); err == nil {
				choices.DiscountPercent = terms.DiscountPercent
			}
			if s.LoanMaxDebt > 0 {
				loans, _ := openLoans(c.State)
				left := s.LoanMaxDebt - loans.debt(p.ID)
				choices.MaxTotal = &left
			}
			return choices
		},
		Apply: takeLoan,
	})

	// Paying off early costs all that is left, interest included.
	repayable := func(c *Context, p *Player) []Loan {
		loans, err := openLoans(c.State)
		if err != nil {
			return nil
		}
		cash := spendable(c, p)
		return slices.DeleteFunc(loans.of(p.ID), func(l Loan) bool { return l.Remaining() > cash })
	}
	r.Action(Action{
		Name:      "repay_loan",
		Phase:     AnyPhase,
		Available: func(c *Context, p *Player) bool { return len(repayable(c, p)) > 0 },
		Choices:   func(c *Context, p *Player) any { return repayable(c, p) },
		Apply: func(c *Context, p *Player, params json.RawMessage) error {
			in, err := decode[struct {
				ID int `json:"id"`
			}](params)
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(repayable(c, p), func(l Loan) bool { return l.ID == in.ID }) {
				return fmt.Errorf("%w: no loan you can pay off", ErrInvalidMove)
			}
			loans, err := openLoans(c.State)
			if err != nil {
				return err
			}
			i := slices.IndexFunc(loans.Open, func(l Loan) bool { return l.ID == in.ID })
			rest := loans.Open[i].Remaining()
			p.Cash -= rest
			c.Record(Entry{Type: LogLoanRepaid, Player: p.ID, Amount: rest})
			loans.Open = slices.Delete(loans.Open, i, i+1)
			return c.Store(keyLoans, loans)
		},
	})

	On(r, payInstalments)
}

func takeLoan(c *Context, p *Player, params json.RawMessage) error {
	in, err := decode[struct {
		Amount int `json:"amount"`
		Rounds int `json:"rounds"`
	}](params)
	if err != nil {
		return err
	}
	s := c.Board.Settings
	terms, err := loanTerms(c, p)
	if err != nil {
		return err
	}
	quote, err := loan.Calculate(in.Amount, in.Rounds, terms)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidMove, err)
	}
	loans, err := openLoans(c.State)
	if err != nil {
		return err
	}
	if s.LoanMaxDebt > 0 && loans.debt(p.ID)+quote.Total > s.LoanMaxDebt {
		return fmt.Errorf("%w: the debt limit is %d", ErrInvalidMove, s.LoanMaxDebt)
	}
	loans.LastID++
	loans.Open = append(loans.Open, Loan{ID: loans.LastID, Player: p.ID, Amount: in.Amount, Discount: terms.DiscountPercent, Payments: quote.Payments})
	p.Cash += in.Amount
	c.Record(Entry{Type: LogLoanTaken, Player: p.ID, Amount: in.Amount, Percent: terms.DiscountPercent})
	return c.Store(keyLoans, loans)
}

// loanTerms are the terms for this player: the further behind in the
// ranking, the more of the interest is taken off.
func loanTerms(c *Context, p *Player) (loan.Terms, error) {
	s := c.Board.Settings
	standings, err := c.Standings, error(nil)
	if len(standings) != len(c.Players) {
		standings, err = c.standings()
	}
	return loan.Terms{
		BasePercent:     s.LoanBasePercent,
		PerRoundPercent: s.LoanRoundPercent,
		DiscountPercent: s.LoanRankDiscountPercent * underdog(standings, p.ID) / 100,
	}, err
}

// LoanQuote says what a loan would cost this player now.
func (e *Engine) LoanQuote(m board.Map, s State, playerID uuid.UUID, amount, rounds int) (loan.Quote, error) {
	c := &Context{State: &s, Board: m, Dice: e.Dice, engine: e}
	p := s.Player(playerID)
	if p == nil || !m.Settings.LoansEnabled {
		return loan.Quote{}, ErrNotAvailable
	}
	terms, err := loanTerms(c, p)
	if err != nil {
		return loan.Quote{}, err
	}
	return loan.Calculate(amount, rounds, terms)
}

// payInstalments collects from the player whose turn ends. Their cash can
// become negative.
func payInstalments(c *Context, e *TurnEnding) error {
	loans, err := openLoans(c.State)
	if err != nil || len(loans.of(e.Player.ID)) == 0 {
		return err
	}
	for i := range loans.Open {
		l := &loans.Open[i]
		if l.Player != e.Player.ID {
			continue
		}
		due := l.Payments[0]
		l.Payments = l.Payments[1:]
		e.Player.Cash -= due
		c.Record(Entry{Type: LogLoanPayment, Player: e.Player.ID, Amount: due})
	}
	loans.Open = slices.DeleteFunc(loans.Open, func(l Loan) bool { return len(l.Payments) == 0 })
	return c.Store(keyLoans, loans)
}

func openLoans(s *State) (Loans, error) {
	var loans Loans
	err := s.Load(keyLoans, &loans)
	return loans, err
}

func (l Loans) of(player uuid.UUID) []Loan {
	var own []Loan
	for _, loan := range l.Open {
		if loan.Player == player {
			own = append(own, loan)
		}
	}
	return own
}

func (l Loans) debt(player uuid.UUID) int {
	total := 0
	for _, loan := range l.of(player) {
		total += loan.Remaining()
	}
	return total
}
