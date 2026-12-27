package board

import (
	"encoding/json"
	"fmt"
)

// Settings are the rules of a game. A map holds its recommended preset,
// which can be overridden when a game is created. Keys missing in JSON
// keep the value of DefaultSettings.
//
// Every setting needs an entry in settingSpecs.
type Settings struct {
	StartCash          int  `json:"start_cash"`
	StartBonus         int  `json:"start_bonus"`
	DoubleBonusOnStart bool `json:"double_bonus_on_start"`

	DiceCount        int  `json:"dice_count"`
	DiceSides        int  `json:"dice_sides"`
	DoublesRollAgain bool `json:"doubles_roll_again"`

	AutoRoutes         bool `json:"auto_routes"`
	RouteChangePercent int  `json:"route_change_percent"`

	RentPercent         int  `json:"rent_percent"`
	DoubleRentFullGroup bool `json:"double_rent_full_group"`
	AuctionsEnabled     bool `json:"auctions_enabled"`

	BuildingEnabled   bool `json:"building_enabled"`
	BuildWithoutGroup bool `json:"build_without_group"`
	EvenBuilding      bool `json:"even_building"`

	BailAllowed bool `json:"bail_allowed"`
	Bail        int  `json:"bail"`
	PrisonTurns int  `json:"prison_turns"`
	PrisonRent  bool `json:"prison_rent"`

	LoansEnabled            bool `json:"loans_enabled"`
	LoanMaxDebt             int  `json:"loan_max_debt"` // 0 for no limit
	LoanBasePercent         int  `json:"loan_base_percent"`
	LoanRoundPercent        int  `json:"loan_round_percent"`
	LoanRankDiscountPercent int  `json:"loan_rank_discount_percent"`

	LuckyDiceEnabled  bool `json:"lucky_dice_enabled"`
	LuckyDicePrice    int  `json:"lucky_dice_price"`
	LuckyDiceRolls    int  `json:"lucky_dice_rolls"`
	LuckyDiceCooldown int  `json:"lucky_dice_cooldown"`
	CheatDiceEnabled  bool `json:"cheat_dice_enabled"`
	CheatDicePrice    int  `json:"cheat_dice_price"`
	CheatDiceRolls    int  `json:"cheat_dice_rolls"`
	CheatDiceCooldown int  `json:"cheat_dice_cooldown"`

	RobberEnabled        bool `json:"robber_enabled"`
	RobberPrice          int  `json:"robber_price"`
	RobberSuccessPercent int  `json:"robber_success_percent"`

	AttackEnabled       bool `json:"attack_enabled"`
	AttackPrice         int  `json:"attack_price"`
	AttackDamagePercent int  `json:"attack_damage_percent"`
	AttackRadius        int  `json:"attack_radius"`
	AttackTurns         int  `json:"attack_turns"`

	// Rules turns on optional rules by name, each with its own settings.
	Rules map[string]json.RawMessage `json:"rules,omitempty"`
}

// DefaultSettings returns the settings of a new map.
func DefaultSettings() Settings {
	return Settings{
		StartCash:               1500,
		StartBonus:              200,
		DiceCount:               2,
		DiceSides:               6,
		AutoRoutes:              true,
		RouteChangePercent:      10,
		RentPercent:             100,
		AuctionsEnabled:         true,
		BuildingEnabled:         true,
		BailAllowed:             true,
		Bail:                    50,
		PrisonTurns:             3,
		PrisonRent:              true,
		LoansEnabled:            true,
		LoanBasePercent:         5,
		LoanRoundPercent:        1,
		LoanRankDiscountPercent: 50,
		LuckyDicePrice:          100,
		LuckyDiceRolls:          2,
		LuckyDiceCooldown:       3,
		CheatDicePrice:          150,
		CheatDiceRolls:          2,
		CheatDiceCooldown:       3,
		RobberPrice:             200,
		AttackPrice:             250,
		AttackDamagePercent:     50,
		AttackRadius:            1,
		AttackTurns:             10,
		RobberSuccessPercent:    30,
	}
}

// SettingSpec describes a setting, so that a client can build a form.
type SettingSpec struct {
	Key         string `json:"key"`
	Type        string `json:"type"` // "integer" or "boolean"
	Group       string `json:"group"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Default     any    `json:"default"`
	Min         *int   `json:"min,omitempty"`
	Max         *int   `json:"max,omitempty"`
}

const maxMoney = 1_000_000_000

func number(group, key, label, description string, lowest, highest int) SettingSpec {
	return SettingSpec{Key: key, Type: "integer", Group: group, Label: label, Description: description, Min: &lowest, Max: &highest}
}

func toggle(group, key, label, description string) SettingSpec {
	return SettingSpec{Key: key, Type: "boolean", Group: group, Label: label, Description: description}
}

var settingSpecs = []SettingSpec{
	number("money", "start_cash", "Starting cash", "Money of every player at the start", 0, maxMoney),
	number("money", "start_bonus", "Start bonus", "Paid for passing or reaching the start field", 0, maxMoney),
	toggle("money", "double_bonus_on_start", "Double bonus on start", "Ending a move on the start field pays the bonus twice"),
	number("dice", "dice_count", "Dice", "Number of dice", 1, 10),
	number("dice", "dice_sides", "Sides", "Sides of each die", 2, 100),
	toggle("dice", "doubles_roll_again", "Doubles roll again", "Equal numbers on all dice give another roll; needs 2 or more dice"),
	toggle("movement", "auto_routes", "Automatic routes", "Crossings take turns through their ways instead of asking the player"),
	number("movement", "route_change_percent", "Detour price", "Percentage of the cash for going another way", 0, 100),
	number("property", "rent_percent", "Rent level", "Percentage of the rents on the map", 0, 1000),
	toggle("property", "double_rent_full_group", "Double rent for a group", "Owning a whole group doubles its rent without houses"),
	toggle("property", "auctions_enabled", "Auctions", "A property that is not bought goes to auction"),
	toggle("building", "building_enabled", "Houses", "Players can build houses"),
	toggle("building", "build_without_group", "Build without the group", "Houses without owning every property of the group"),
	toggle("building", "even_building", "Build evenly", "A lot cannot get more than one house ahead of the others in its group"),
	toggle("prison", "bail_allowed", "Bail", "Players can pay to leave prison"),
	number("prison", "bail", "Bail price", "Price of leaving prison", 0, maxMoney),
	number("prison", "prison_turns", "Prison turns", "Own turns spent in prison", 1, 100),
	toggle("prison", "prison_rent", "Rent in prison", "Owners in prison still receive rent"),
	toggle("loans", "loans_enabled", "Loans", "Players can borrow from the bank at any time"),
	number("loans", "loan_max_debt", "Debt limit", "Most a player may owe with interest, 0 for no limit", 0, maxMoney),
	number("loans", "loan_base_percent", "Base interest", "Interest of every loan in percent", 0, 100),
	number("loans", "loan_round_percent", "Interest per round", "Added interest for every round in percent", 0, 100),
	number("loans", "loan_rank_discount_percent", "Underdog discount", "Interest taken off for the last player in the ranking", 0, 100),
	toggle("special", "lucky_dice_enabled", "Lucky dice", "Players can buy dice that favor high numbers for one turn"),
	number("special", "lucky_dice_price", "Lucky dice price", "Price for one turn", 0, maxMoney),
	number("special", "lucky_dice_rolls", "Lucky dice strength", "The highest of this many rolls counts", 2, 10),
	number("special", "lucky_dice_cooldown", "Lucky dice cooldown", "Own turns to wait before buying again; 0 is no wait", 0, 100),
	toggle("special", "cheat_dice_enabled", "Cheater dice", "Players can buy dice that avoid costly fields for one turn"),
	number("special", "cheat_dice_price", "Cheater dice price", "Price for one turn", 0, maxMoney),
	number("special", "cheat_dice_rolls", "Cheater dice strength", "The safest of this many rolls counts", 2, 10),
	number("special", "cheat_dice_cooldown", "Cheater dice cooldown", "Own turns to wait before buying again; 0 is no wait", 0, 100),
	toggle("special", "robber_enabled", "Robber", "Players can buy a robber who may steal a property or destroy a house"),
	number("special", "robber_price", "Robber price", "Price per attempt", 0, maxMoney),
	number("special", "robber_success_percent", "Robber success", "Chance in percent that the robber succeeds", 0, 100),
	toggle("special", "attack_enabled", "Attack", "Players can call an attack that lowers the value of properties"),
	number("special", "attack_price", "Attack price", "Price per attack", 0, maxMoney),
	number("special", "attack_damage_percent", "Attack damage", "Percentage taken off price and rent", 1, 100),
	number("special", "attack_radius", "Attack radius", "Fields around the target that are hit as well", 0, 20),
	number("special", "attack_turns", "Attack duration", "Turns the damage lasts, 0 for the whole game", 0, 1000),
}

// values returns the settings by their JSON keys.
func (s Settings) values() map[string]any {
	raw, err := json.Marshal(s)
	if err != nil {
		return nil // only invalid JSON in Rules, which cannot be stored
	}
	values := map[string]any{}
	_ = json.Unmarshal(raw, &values)
	return values
}

// Specs describes all settings, with the values of s as defaults.
func (s Settings) Specs() []SettingSpec {
	values := s.values()
	specs := make([]SettingSpec, len(settingSpecs))
	for i, spec := range settingSpecs {
		spec.Default = values[spec.Key]
		specs[i] = spec
	}
	return specs
}

// problems lists the values that are out of range.
func (s Settings) problems() []string {
	var problems []string
	values := s.values()
	for _, spec := range settingSpecs {
		if spec.Type != "integer" {
			continue
		}
		if v, _ := values[spec.Key].(float64); v < float64(*spec.Min) || v > float64(*spec.Max) {
			problems = append(problems, fmt.Sprintf("%s must be %d to %d", spec.Key, *spec.Min, *spec.Max))
		}
	}
	return problems
}
