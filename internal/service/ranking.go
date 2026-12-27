package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

// RankingHistory explains the ranking of a game, move by move.
type RankingHistory struct {
	// Factors are the categories of the score with their weights in this game.
	Factors []engine.FactorWeight `json:"factors"`
	History []RankingPoint        `json:"history"`
}

// RankingPoint is the ranking after one move.
type RankingPoint struct {
	Version   int64             `json:"version"`
	Turn      int               `json:"turn"`
	Standings []engine.Standing `json:"standings"`
	// Stats counts per player what they did up to this move.
	Stats map[uuid.UUID]map[string]int `json:"stats"`
}

// Ranking returns the history of the ranking. It is visible like the replay.
func (s *Games) Ranking(ctx context.Context, gameID, userID uuid.UUID) (RankingHistory, error) {
	states, err := s.Replay(ctx, gameID, userID)
	if err != nil {
		return RankingHistory{}, err
	}
	game, err := getGame(ctx, s.q, gameID)
	if err != nil {
		return RankingHistory{}, err
	}
	var m board.Map
	if err := json.Unmarshal([]byte(game.Board), &m); err != nil {
		return RankingHistory{}, err
	}

	result := RankingHistory{Factors: s.engine.Factors(m), History: []RankingPoint{}}
	for _, row := range states {
		var state engine.State
		if err := json.Unmarshal(row.Data, &state); err != nil {
			return RankingHistory{}, err
		}
		point := RankingPoint{Version: row.Version, Turn: state.Turn, Standings: state.Standings, Stats: map[uuid.UUID]map[string]int{}}
		for _, p := range state.Players {
			point.Stats[p.ID] = p.Stats
		}
		result.History = append(result.History, point)
	}
	return result, nil
}
