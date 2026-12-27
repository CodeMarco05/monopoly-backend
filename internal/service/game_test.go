package service

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database"
	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
	"github.com/CodeMarco05/monopoly-backend/internal/board/boardtest"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

func setup(t *testing.T, users int) (*Games, []uuid.UUID) {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	s := NewGames(db)
	ids := make([]uuid.UUID, users)
	for i := range ids {
		ids[i] = uuid.New()
		if _, err := s.q.UpsertUser(t.Context(), sqlc.UpsertUserParams{ID: ids[i], Username: "u"}); err != nil {
			t.Fatal(err)
		}
	}
	return s, ids
}

func newMap(t *testing.T, s *Games, owner uuid.UUID) uuid.UUID {
	t.Helper()
	m, err := NewMaps(s.db).Create(t.Context(), owner, MapInput{Name: "test", Definition: boardtest.Crossing()})
	if err != nil {
		t.Fatal(err)
	}
	return m.ID
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("got error %v, want %v", got, want)
	}
}

func TestGameLifecycle(t *testing.T) {
	ctx := t.Context()
	s, u := setup(t, 3)
	owner, guest, stranger := u[0], u[1], u[2]

	game, err := s.Create(ctx, owner, NewGame{Name: "private", Password: "secret", MapID: newMap(t, s, owner)})
	if err != nil {
		t.Fatal(err)
	}
	wantErr(t, s.Join(ctx, game.ID, guest, "nope"), ErrWrongPassword)
	wantErr(t, s.Join(ctx, game.ID, guest, "secret"), nil)
	wantErr(t, s.Start(ctx, game.ID, guest), ErrForbidden)
	wantErr(t, s.Start(ctx, game.ID, owner), nil)
	wantErr(t, s.Join(ctx, game.ID, stranger, "secret"), ErrWrongStatus)
	wantErr(t, s.Join(ctx, game.ID, guest, ""), nil) // rejoin

	_, options, err := s.Options(ctx, game.ID, owner)
	wantErr(t, err, nil)
	if len(options) == 0 {
		t.Fatal("owner has no options on the first turn")
	}
	move := Move{BaseVersion: 1, Action: "roll"}
	_, err = s.Act(ctx, game.ID, guest, move)
	wantErr(t, err, engine.ErrNotAvailable)
	_, err = s.Act(ctx, game.ID, owner, move)
	wantErr(t, err, nil)
	_, err = s.Act(ctx, game.ID, guest, move)
	wantErr(t, err, ErrVersionConflict)

	current, err := s.Current(ctx, game.ID, guest)
	wantErr(t, err, nil)
	if current.Version != 2 || current.Action != "roll" {
		t.Fatalf("unexpected state: %+v", current)
	}
	_, err = s.Replay(ctx, game.ID, stranger)
	wantErr(t, err, ErrForbidden)

	wantErr(t, s.Finish(ctx, game.ID, guest), nil)
	wantErr(t, s.Finish(ctx, game.ID, guest), ErrWrongStatus)
	history, err := s.Replay(ctx, game.ID, owner)
	wantErr(t, err, nil)
	if len(history) != 2 {
		t.Fatalf("got %d states, want 2", len(history))
	}
	for id, wins := range map[uuid.UUID]int64{owner: 0, guest: 1} {
		stats, err := s.q.GetUserStats(ctx, id)
		wantErr(t, err, nil)
		if stats.GamesPlayed != 1 || stats.GamesWon != wins || stats.GamesLost != 1-wins {
			t.Fatalf("unexpected stats: %+v", stats)
		}
	}
}

func TestPlayerLimit(t *testing.T) {
	ctx := t.Context()
	s, u := setup(t, 12)

	mapID := newMap(t, s, u[0])

	for _, tt := range []struct{ limit, want int }{{limit: 4, want: 4}, {limit: 0, want: 12}} {
		game, err := s.Create(ctx, u[0], NewGame{Name: "public", MaxPlayers: tt.limit, MapID: mapID})
		if err != nil {
			t.Fatal(err)
		}
		// Everyone joins at once: the limit must hold under concurrency.
		var wg sync.WaitGroup
		for _, id := range u[1:] {
			wg.Go(func() {
				if err := s.Join(ctx, game.ID, id, ""); err != nil && !errors.Is(err, ErrGameFull) {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		players, err := s.q.ListPlayers(ctx, game.ID)
		wantErr(t, err, nil)
		if len(players) != tt.want {
			t.Fatalf("limit %d: got %d players, want %d", tt.limit, len(players), tt.want)
		}
	}

	_, err := s.Create(ctx, u[0], NewGame{Name: "x", MaxPlayers: 1, MapID: mapID})
	wantErr(t, err, ErrInvalidInput)
}

func TestSoloGame(t *testing.T) {
	ctx := t.Context()
	s, u := setup(t, 1)

	game, err := s.Create(ctx, u[0], NewGame{Name: "solo", MapID: newMap(t, s, u[0])})
	wantErr(t, err, nil)
	wantErr(t, s.Start(ctx, game.ID, u[0]), nil)
	_, err = s.Act(ctx, game.ID, u[0], Move{BaseVersion: 1, Action: "roll"})
	wantErr(t, err, nil)

	stats, err := s.q.GetUserStats(ctx, u[0])
	wantErr(t, err, nil)
	if stats.GamesStarted != 1 || stats.DiceRolls != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// Deleting a running game removes its players and states.
	wantErr(t, s.Delete(ctx, game.ID, uuid.New()), ErrForbidden)
	wantErr(t, s.Delete(ctx, game.ID, u[0]), nil)
	wantErr(t, s.Delete(ctx, game.ID, u[0]), ErrNotFound)
	states, err := s.q.ListStates(ctx, game.ID)
	wantErr(t, err, nil)
	players, err := s.q.ListPlayers(ctx, game.ID)
	wantErr(t, err, nil)
	if len(states) != 0 || len(players) != 0 {
		t.Fatalf("left over: %d states, %d players", len(states), len(players))
	}
}
