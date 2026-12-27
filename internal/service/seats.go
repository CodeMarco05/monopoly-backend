package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/domain"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
)

// Seat lets the owner put another user into a waiting game.
func (s *Games) Seat(ctx context.Context, gameID, ownerID, userID uuid.UUID) error {
	if err := s.requireOwnerWaiting(ctx, s.q, gameID, ownerID); err != nil {
		return err
	}
	return s.addPlayer(ctx, gameID, userID)
}

// Unseat lets the owner take a player out of a waiting game.
func (s *Games) Unseat(ctx context.Context, gameID, ownerID, userID uuid.UUID) error {
	return s.changed(gameID, s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := s.requireOwnerWaiting(ctx, q, gameID, ownerID); err != nil {
			return err
		}
		if userID == ownerID {
			return ErrForbidden
		}
		return q.RemovePlayer(ctx, sqlc.RemovePlayerParams{GameID: gameID, UserID: userID})
	}))
}

func (s *Games) requireOwnerWaiting(ctx context.Context, q *sqlc.Queries, gameID, ownerID uuid.UUID) error {
	game, err := getGame(ctx, q, gameID)
	switch {
	case err != nil:
		return err
	case game.OwnerID != ownerID:
		return ErrForbidden
	case game.Status != string(domain.StatusWaiting):
		return ErrWrongStatus
	}
	return nil
}

// Snapshot is the position of a running game, for server side players.
type Snapshot struct {
	Version int64
	Board   board.Map
	State   engine.State
}

// Snapshot returns the current position. It is not for clients: it does not
// check who asks.
func (s *Games) Snapshot(ctx context.Context, gameID uuid.UUID) (Snapshot, error) {
	game, err := getGame(ctx, s.q, gameID)
	if err != nil {
		return Snapshot{}, err
	}
	if game.Status != string(domain.StatusRunning) {
		return Snapshot{}, ErrWrongStatus
	}
	m, row, state, err := load(ctx, s.q, gameID)
	return Snapshot{Version: row.Version, Board: m, State: state}, err
}
