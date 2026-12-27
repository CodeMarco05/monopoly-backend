package engine

import "encoding/json"

// StatusPrison marks a player who is in prison. Its data is Prison.
const StatusPrison = "prison"

const bail = 50

// Prison is the meta information of StatusPrison.
type Prison struct {
	Reason    string `json:"reason"`
	TurnsLeft int    `json:"turns_left"`
}

func prisonActions() []Action {
	return []Action{{
		Name:  "pay_bail",
		Phase: PhaseTurn,
		Available: func(s *State, p *Player) bool {
			return s.IsTurn(p.ID) && p.Status(StatusPrison) != nil && p.Cash >= bail
		},
		Apply: func(_ *State, p *Player, _ json.RawMessage) error {
			p.Cash -= bail
			p.RemoveStatus(StatusPrison)
			return nil
		},
	}}
}

// servePrisonTurn counts down the sentence at the end of a turn.
func servePrisonTurn(p *Player) error {
	status := p.Status(StatusPrison)
	if status == nil {
		return nil
	}
	var prison Prison
	if err := json.Unmarshal(status.Data, &prison); err != nil {
		return err
	}
	prison.TurnsLeft--
	if prison.TurnsLeft <= 0 {
		p.RemoveStatus(StatusPrison)
		return nil
	}
	return p.SetStatus(StatusPrison, status.SinceTurn, prison)
}
