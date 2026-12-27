package engine

// Rules returns the modules of the game. Wire in new ones here.
func Rules() []Module {
	return []Module{Turns, Movement, Routing, Salary, Properties, Building, Attack, Auctions, Taxes, PrisonRules, PowerDice, Robber, Banking, Trading}
}
