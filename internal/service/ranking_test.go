package service

import (
	"math"
	"testing"
)

func TestRankingHistory(t *testing.T) {
	ctx := t.Context()
	s, u := setup(t, 2)
	game, err := s.Create(ctx, u[0], NewGame{Name: "g", Password: "pw", MapID: newMap(t, s, u[0])})
	wantErr(t, err, nil)
	wantErr(t, s.Start(ctx, game.ID, u[0]), nil)
	_, err = s.Act(ctx, game.ID, u[0], Move{BaseVersion: 1, Action: "roll"})
	wantErr(t, err, nil)

	ranking, err := s.Ranking(ctx, game.ID, u[0])
	wantErr(t, err, nil)
	if len(ranking.History) != 2 || len(ranking.Factors) == 0 {
		t.Fatalf("ranking %+v", ranking)
	}
	last := ranking.History[1]
	if last.Stats[u[0]]["dice_rolls"] != 1 {
		t.Fatalf("stats %+v", last.Stats)
	}
	// The points explain the score.
	for _, standing := range last.Standings {
		total := 0.0
		for _, points := range standing.Points {
			total += points
		}
		if math.Abs(total-float64(standing.Score)) > 1 {
			t.Fatalf("points %v do not add up to %d", standing.Points, standing.Score)
		}
	}
	// A private game is closed to others.
	_, err = s.Ranking(ctx, game.ID, u[1])
	wantErr(t, err, ErrForbidden)
}
