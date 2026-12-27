package engine

// Salary pays the start bonus for passing or reaching the start field.
func Salary(r *Registry) {
	On(r, func(c *Context, e *Stepped) error {
		if e.Field.ID == c.Board.Start {
			e.Player.Cash += c.Board.Settings.StartBonus
			e.Player.Count(StatStartsPassed, 1)
			c.Record(Entry{Type: LogSalary, Player: e.Player.ID, Amount: c.Board.Settings.StartBonus})
		}
		return nil
	})
	On(r, func(c *Context, e *Landed) error {
		if e.Field.ID == c.Board.Start && c.Board.Settings.DoubleBonusOnStart {
			e.Player.Cash += c.Board.Settings.StartBonus
			c.Record(Entry{Type: LogSalary, Player: e.Player.ID, Amount: c.Board.Settings.StartBonus})
		}
		return nil
	})
}
