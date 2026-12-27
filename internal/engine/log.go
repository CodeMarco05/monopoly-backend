package engine

import "github.com/google/uuid"

// Entry types of the log. ENDPOINTS.md describes their fields.
const (
	LogRolled         = "rolled"
	LogMoved          = "moved"
	LogSalary         = "salary"
	LogPaidRent       = "paid_rent"
	LogPaidTax        = "paid_tax"
	LogSentToPrison   = "sent_to_prison"
	LogLeftPrison     = "left_prison"
	LogBought         = "bought"
	LogSkipped        = "skipped"
	LogAuctionStarted = "auction_started"
	LogBid            = "bid"
	LogPassed         = "passed"
	LogAuctionWon     = "auction_won"
	LogAuctionUnsold  = "auction_unsold"
	LogBuilt          = "built"
	LogBoughtDice     = "bought_dice"
	LogRobberHired    = "robber_hired"
	LogRobberyFailed  = "robbery_failed"
	LogLotStolen      = "lot_stolen"
	LogHouseDestroyed = "house_destroyed"
	LogTradeProposed  = "trade_proposed"
	LogTradeAccepted  = "trade_accepted"
	LogTradeRejected  = "trade_rejected"
	LogTradeCancelled = "trade_cancelled"
	LogTurnStarted    = "turn_started"
	LogAttack         = "attack"
	LogValueRestored  = "value_restored"
	LogLoanTaken      = "loan_taken"
	LogLoanPayment    = "loan_payment"
	LogLoanRepaid     = "loan_repaid"
	LogRouteTaken     = "route_taken"
)

// Entry is one thing that happened during a move, for clients to show.
// Which fields are set depends on the type.
type Entry struct {
	Type   string     `json:"type"`
	Player uuid.UUID  `json:"player"`          // who did it, or to whom it happened
	Other  *uuid.UUID `json:"other,omitempty"` // the second player involved
	Lot    string     `json:"lot,omitempty"`   // field ID
	Lots   []string   `json:"lots,omitempty"`  // field IDs
	From   string     `json:"from,omitempty"`  // field ID
	To     string     `json:"to,omitempty"`    // field ID
	Amount int        `json:"amount,omitempty"`
	Dice   []int      `json:"dice,omitempty"`
	Kind   string     `json:"kind,omitempty"`
	// Percent is the value an attack takes off.
	Percent int    `json:"percent,omitempty"`
	Trade   *Trade `json:"trade,omitempty"`
}

// Record adds to the log of the current move. New rules should record
// everything a client might want to animate.
func (s *State) Record(e Entry) {
	s.Log = append(s.Log, e)
}
