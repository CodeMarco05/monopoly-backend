package engine

import "encoding/json"

// PhaseTurn is the normal phase, in which one player has their turn.
const PhaseTurn = "turn"

func turnActions() []Action {
	return []Action{{
		Name:      "end_turn",
		Phase:     PhaseTurn,
		Available: func(s *State, p *Player) bool { return s.IsTurn(p.ID) },
		Apply: func(s *State, p *Player, _ json.RawMessage) error {
			if err := servePrisonTurn(p); err != nil {
				return err
			}
			s.Current = (s.Current + 1) % len(s.Players)
			s.Turn++
			return nil
		},
	}}
}
