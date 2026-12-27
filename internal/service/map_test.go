package service

import (
	"testing"

	"github.com/CodeMarco05/monopoly-backend/internal/board/boardtest"
)

func TestMaps(t *testing.T) {
	ctx := t.Context()
	games, u := setup(t, 2)
	maps := NewMaps(games.db)
	owner, other := u[0], u[1]

	draft := MapInput{Name: "draft"}
	m, err := maps.Create(ctx, owner, draft)
	wantErr(t, err, nil)
	if len(m.Problems) == 0 {
		t.Fatal("an empty map must have problems")
	}
	_, err = games.Create(ctx, owner, NewGame{Name: "g", MapID: m.ID})
	wantErr(t, err, ErrInvalidInput)
	_, err = maps.Get(ctx, m.ID, other)
	wantErr(t, err, ErrNotFound)
	_, err = maps.Update(ctx, m.ID, other, draft)
	wantErr(t, err, ErrNotFound)
	draft.Public = true
	_, err = maps.Update(ctx, m.ID, owner, draft)
	wantErr(t, err, ErrInvalidInput)

	done := MapInput{Name: "done", Public: true, Definition: boardtest.Crossing()}
	_, err = maps.Update(ctx, m.ID, owner, done)
	wantErr(t, err, nil)
	game, err := games.Create(ctx, other, NewGame{
		Name: "g", MapID: m.ID, Settings: []byte(`{"start_cash":2000,"bail_allowed":false}`),
	})
	wantErr(t, err, nil)
	_, err = games.Create(ctx, other, NewGame{Name: "g", MapID: m.ID, Settings: []byte(`{"dice_sides":0}`)})
	wantErr(t, err, ErrInvalidInput)

	_, err = games.Create(ctx, other, NewGame{Name: "g", MapID: m.ID, Settings: []byte(`{"start_cahs":1}`)})
	wantErr(t, err, ErrInvalidInput)

	// The game keeps its board when the map changes or disappears.
	wantErr(t, maps.Delete(ctx, m.ID, owner), nil)
	b, err := games.Board(ctx, game.ID, other)
	wantErr(t, err, nil)
	if len(b.Fields) != len(done.Definition.Fields) {
		t.Fatalf("board has %d fields", len(b.Fields))
	}
	// Overridden settings apply, the others keep the map's preset.
	if s := b.Settings; s.StartCash != 2000 || s.BailAllowed || s.DiceCount != 1 {
		t.Fatalf("unexpected settings: %+v", s)
	}
}
