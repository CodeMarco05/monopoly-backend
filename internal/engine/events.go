package engine

import "github.com/CodeMarco05/monopoly-backend/internal/board"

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
