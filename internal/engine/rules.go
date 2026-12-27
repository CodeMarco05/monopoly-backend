package engine

import "slices"

// Rules returns all actions of the game. Register new ones here.
func Rules() []Action {
	return slices.Concat(turnActions(), prisonActions(), auctionActions())
}
