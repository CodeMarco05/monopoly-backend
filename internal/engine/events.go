package engine

import "github.com/CodeMarco05/monopoly-backend/internal/board"

// Rolling is emitted after a player rolled. Hooks can change the dice.
type Rolling struct {
	Player *Player
	Dice   []int
}

// Hazard asks whether ending a move on a field would cost the player
// something. Rules that take something set Costs.
type Hazard struct {
	Player *Player
	Field  board.Field
	Costs  bool
}

// Pricing is emitted before a property is offered for sale.
type Pricing struct {
	Field board.Field
	Price int
}

// TurnEnding is emitted before the turn passes to the next player.
type TurnEnding struct{ Player *Player }

// Stepped is emitted for every field a player walks onto.
type Stepped struct {
	Player *Player
	Field  board.Field
}

// Landed is emitted for the field on which a move ends.
type Landed struct {
	Player *Player
	Field  board.Field
}

// RentDue is emitted before rent is paid. Hooks can change the amount or
// waive it. A waived rent stays waived, whatever the amount.
type RentDue struct {
	Payer, Owner *Player
	Field        board.Field
	Amount       int
	Waived       bool
}
