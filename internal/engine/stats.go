package engine

// Stats a game counts per player. The service adds them to the totals of
// the users as the game goes on.
const (
	StatDiceRolls        = "dice_rolls"
	StatStartsPassed     = "starts_passed"
	StatPropertiesBought = "properties_bought" // bought or won at auction
	StatAuctionsWon      = "auctions_won"
	StatHousesBuilt      = "houses_built"
	StatRentPaid         = "rent_paid"
	StatRentCollected    = "rent_collected"
	StatTaxesPaid        = "taxes_paid"
	StatPrisonVisits     = "prison_visits"
)

// Count adds to one of the player's stats.
func (p *Player) Count(stat string, n int) {
	if p.Stats == nil {
		p.Stats = map[string]int{}
	}
	p.Stats[stat] += n
}
