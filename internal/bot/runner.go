package bot

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/domain"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

// Runner lets the bots move whenever their games change.
type Runner struct {
	games *service.Games
	bots  map[uuid.UUID]Profile
	delay time.Duration // pause before a move, so that players can follow

	mu      sync.Mutex
	pending map[uuid.UUID]bool
	memory  map[[2]uuid.UUID]*Memory
	closed  bool
	wg      sync.WaitGroup
}

// NewRunner registers the bots and picks up games that are already running.
func NewRunner(ctx context.Context, db *sql.DB, games *service.Games, delay time.Duration) (*Runner, error) {
	bots, err := register(ctx, db)
	if err != nil {
		return nil, err
	}
	r := &Runner{
		games: games, bots: bots, delay: delay,
		pending: map[uuid.UUID]bool{}, memory: map[[2]uuid.UUID]*Memory{},
	}
	return r, nil
}

// Resume lets the bots continue in running games, after a restart.
func (r *Runner) Resume(ctx context.Context) error {
	for id := range r.bots {
		games, err := r.games.ListMine(ctx, id)
		if err != nil {
			return err
		}
		for _, g := range games {
			if g.Status == domain.StatusRunning {
				r.Notify(g.ID)
			}
		}
	}
	return nil
}

// Notify tells the runner that a game changed. It never blocks.
func (r *Runner) Notify(gameID uuid.UUID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.pending[gameID] {
		return
	}
	r.pending[gameID] = true
	r.wg.Add(1)
	time.AfterFunc(r.delay, func() {
		defer r.wg.Done()
		r.mu.Lock()
		delete(r.pending, gameID)
		closed := r.closed
		r.mu.Unlock()
		if !closed {
			r.step(context.Background(), gameID)
		}
	})
}

// Close stops the bots and waits for moves in progress.
func (r *Runner) Close() {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	r.wg.Wait()
}

// step makes at most one bot move. The move changes the game, which leads
// to the next step.
func (r *Runner) step(ctx context.Context, gameID uuid.UUID) {
	snapshot, err := r.games.Snapshot(ctx, gameID)
	if errors.Is(err, service.ErrNotFound) || errors.Is(err, service.ErrWrongStatus) {
		return
	}
	if err != nil {
		slog.Error("bot: load game", "game", gameID, "error", err)
		return
	}

	// The player whose turn it is goes last, so that bots answer auctions
	// and offers first.
	var order, current []uuid.UUID
	for _, p := range snapshot.State.Players {
		if snapshot.State.IsTurn(p.ID) {
			current = append(current, p.ID)
		} else {
			order = append(order, p.ID)
		}
	}
	for _, id := range append(order, current...) {
		profile, isBot := r.bots[id]
		if !isBot {
			continue
		}
		_, options, err := r.games.Options(ctx, gameID, id)
		if err != nil {
			slog.Error("bot: options", "game", gameID, "error", err)
			return
		}
		move, ok := Decide(profile, View{
			Board: snapshot.Board, State: snapshot.State, Me: id, Options: options,
			Memory: r.memoryOf(gameID, id),
		})
		if !ok {
			continue
		}
		err = r.act(ctx, gameID, id, snapshot.Version, move)
		if err != nil && !errors.Is(err, service.ErrVersionConflict) {
			// A rejected idea must not stall the game: do the plain thing.
			slog.Error("bot: move", "game", gameID, "action", move.Action, "error", err)
			if plain, ok := carryOn(newBrain(profile, View{Options: options})); ok {
				err = r.act(ctx, gameID, id, snapshot.Version, plain)
			}
		}
		if errors.Is(err, service.ErrVersionConflict) {
			r.Notify(gameID) // somebody was faster, look again
		} else if err != nil {
			slog.Error("bot: move", "game", gameID, "error", err)
		}
		return
	}
}

func (r *Runner) act(ctx context.Context, gameID, botID uuid.UUID, version int64, move Move) error {
	var params json.RawMessage
	if move.Params != nil {
		raw, err := json.Marshal(move.Params)
		if err != nil {
			return err
		}
		params = raw
	}
	_, err := r.games.Act(ctx, gameID, botID, service.Move{BaseVersion: version, Action: move.Action, Params: params})
	return err
}

func (r *Runner) memoryOf(gameID, botID uuid.UUID) *Memory {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := [2]uuid.UUID{gameID, botID}
	if r.memory[key] == nil {
		r.memory[key] = &Memory{Asked: map[string]int{}}
	}
	return r.memory[key]
}
