package bot

// Profile is the character of a bot. All decisions share the same logic
// and differ only in these numbers.
type Profile struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`

	// Reserve is the cash the bot likes to keep, in percent of the
	// starting cash.
	Reserve int `json:"-"`
	// Appetite is how much of a property's worth it bids, in percent.
	Appetite int `json:"-"`
	// TradeMargin is the profit it wants from a trade, in percent.
	TradeMargin int `json:"-"`
	// LoanRounds is how long it takes to pay a loan back.
	LoanRounds int `json:"-"`
	// Attacks says whether it buys robbers and attacks.
	Attacks bool `json:"-"`
}

// Profiles lists the personalities. Add or remove entries as you like.
var Profiles = []Profile{
	{Key: "cautious", Name: "Carla Careful", Description: "keeps a thick cushion and rarely takes risks",
		Reserve: 25, Appetite: 85, TradeMargin: 25, LoanRounds: 5},
	{Key: "balanced", Name: "Ben Balanced", Description: "buys sensibly and fights for complete groups",
		Reserve: 12, Appetite: 105, TradeMargin: 10, LoanRounds: 8, Attacks: true},
	{Key: "aggressive", Name: "Axel Allin", Description: "spends almost everything and likes to sabotage",
		Reserve: 4, Appetite: 130, TradeMargin: 5, LoanRounds: 12, Attacks: true},
}

func profile(key string) (Profile, bool) {
	for _, p := range Profiles {
		if p.Key == key {
			return p, true
		}
	}
	return Profile{}, false
}
