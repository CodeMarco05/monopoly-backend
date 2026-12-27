package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
	"github.com/CodeMarco05/monopoly-backend/internal/domain"
)

// A join code invites to a game: whoever has it can join without the
// password. Only players get to see it.

const codeLength = 8 // 40 random bits, too many to guess

func newJoinCode() sql.NullString {
	return sql.NullString{String: rand.Text()[:codeLength], Valid: true}
}

// Invite is what somebody with a join code sees before joining.
type Invite struct {
	domain.Game
	PlayerCount int `json:"player_count"`
}

// gameByCode finds a game. Codes are not case sensitive and may be typed
// with spaces or dashes.
func (s *Games) gameByCode(ctx context.Context, code string) (sqlc.Game, error) {
	code = strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(code))
	game, err := s.q.GetGameByCode(ctx, sql.NullString{String: code, Valid: true})
	if errors.Is(err, sql.ErrNoRows) {
		return sqlc.Game{}, ErrNotFound
	}
	return game, err
}

// Invite describes the game behind a code.
func (s *Games) Invite(ctx context.Context, code string) (Invite, error) {
	game, err := s.gameByCode(ctx, code)
	if err != nil {
		return Invite{}, err
	}
	players, err := s.q.ListPlayers(ctx, game.ID)
	return Invite{Game: toGame(game), PlayerCount: len(players)}, err
}

// JoinByCode adds the user to the game behind a code and returns it.
func (s *Games) JoinByCode(ctx context.Context, code string, userID uuid.UUID) (domain.GameDetail, error) {
	game, err := s.gameByCode(ctx, code)
	if err != nil {
		return domain.GameDetail{}, err
	}
	if err := s.addPlayer(ctx, game.ID, userID); err != nil {
		return domain.GameDetail{}, err
	}
	return s.Get(ctx, game.ID, userID)
}

// NewCode replaces the join code, so that shared links stop working. Only
// the owner can do that.
func (s *Games) NewCode(ctx context.Context, gameID, userID uuid.UUID) (string, error) {
	code := newJoinCode()
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		game, err := getGame(ctx, q, gameID)
		if err != nil {
			return err
		}
		if game.OwnerID != userID {
			return ErrForbidden
		}
		return q.SetJoinCode(ctx, sqlc.SetJoinCodeParams{ID: gameID, JoinCode: code})
	})
	return code.String, s.changed(gameID, err)
}
