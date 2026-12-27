package engine

// Rules returns the modules of the game. Wire in new ones here.
func Rules() []Module {
	return []Module{Turns, Movement, Salary, Properties, Building, Auctions, Taxes, PrisonRules}
}
