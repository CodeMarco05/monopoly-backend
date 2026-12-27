package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/domain"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
	"github.com/CodeMarco05/monopoly-backend/internal/loan"
)

// Errors returned by Games. Check them with errors.Is.
var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrWrongPassword   = errors.New("wrong password")
	ErrGameFull        = errors.New("game is full")
	ErrWrongStatus     = errors.New("not possible in the current game status")
	ErrForbidden       = errors.New("not allowed")
	ErrVersionConflict = errors.New("game state has changed")
)

// minPlayerLimit is the smallest player limit a game can have. It can be
// started with fewer players, even by the owner alone.
const minPlayerLimit = 2

// Games manages games, their players and their saved states.
type Games struct {
	db     *sql.DB
	q      *sqlc.Queries
	engine *engine.Engine
	// OnChange is called after a game was changed. It is optional.
	OnChange func(gameID uuid.UUID)
}

func (s *Games) changed(gameID uuid.UUID, err error) error {
	if err == nil && s.OnChange != nil {
		s.OnChange(gameID)
	}
	return err
}

// NewGames returns a game service backed by db.
func NewGames(db *sql.DB) *Games {
	return &Games{db: db, q: sqlc.New(db), engine: engine.New(engine.Rules()...)}
}

// NewGame describes a game to create.
type NewGame struct {
	Name       string
	MapID      uuid.UUID
	Password   string // empty for a public game
	MaxPlayers int    // 0 for no limit
	// Settings overrides single settings of the map, as JSON like
	// {"start_cash":2000}. Empty keeps the map's preset.
	Settings json.RawMessage
}

// Create stores a new game and adds its owner as the first player.
func (s *Games) Create(ctx context.Context, ownerID uuid.UUID, in NewGame) (domain.Game, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return domain.Game{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if in.MaxPlayers != 0 && in.MaxPlayers < minPlayerLimit {
		return domain.Game{}, fmt.Errorf("%w: player limit must be 0 or at least %d", ErrInvalidInput, minPlayerLimit)
	}

	var hash sql.NullString
	if in.Password != "" {
		b, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return domain.Game{}, fmt.Errorf("%w: password is longer than 72 bytes", ErrInvalidInput)
		}
		if err != nil {
			return domain.Game{}, fmt.Errorf("hash password: %w", err)
		}
		hash = sql.NullString{String: string(b), Valid: true}
	}

	var game sqlc.Game
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		m, err := getVisibleMap(ctx, q, in.MapID, ownerID)
		if err != nil {
			return err
		}
		def, err := decodeMap(m.Definition)
		if err != nil {
			return err
		}
		if len(in.Settings) > 0 {
			decoder := json.NewDecoder(bytes.NewReader(in.Settings))
			decoder.DisallowUnknownFields() // catch typos
			if err := decoder.Decode(&def.Settings); err != nil {
				return fmt.Errorf("%w: settings: %v", ErrInvalidInput, err)
			}
		}
		if problems := def.Validate(); len(problems) > 0 {
			return fmt.Errorf("%w: map is not playable: %s", ErrInvalidInput, strings.Join(problems, "; "))
		}
		snapshot, err := json.Marshal(def)
		if err != nil {
			return err
		}
		game, err = q.CreateGame(ctx, sqlc.CreateGameParams{
			ID:           uuid.New(),
			Name:         name,
			OwnerID:      ownerID,
			PasswordHash: hash,
			MaxPlayers:   sql.NullInt64{Int64: int64(in.MaxPlayers), Valid: in.MaxPlayers != 0},
			MapID:        uuid.NullUUID{UUID: m.ID, Valid: true},
			Board:        string(snapshot),
			JoinCode:     newJoinCode(),
		})
		if err != nil {
			return err
		}
		return q.AddPlayer(ctx, sqlc.AddPlayerParams{GameID: game.ID, UserID: ownerID, Seat: 1})
	})
	if err != nil {
		return domain.Game{}, fmt.Errorf("create game: %w", err)
	}
	return toGame(game), nil
}

// ListOpen returns the games that are still waiting for players,
// public and private ones.
func (s *Games) ListOpen(ctx context.Context) ([]domain.Game, error) {
	games, err := s.q.ListWaitingGames(ctx)
	return toGames(games), err
}

// ListMine returns every game the user is part of.
func (s *Games) ListMine(ctx context.Context, userID uuid.UUID) ([]domain.Game, error) {
	games, err := s.q.ListUserGames(ctx, userID)
	return toGames(games), err
}

// Join adds the user to a waiting game. A user who is already a player
// can rejoin at any time without the password.
func (s *Games) Join(ctx context.Context, gameID, userID uuid.UUID, password string) error {
	// The password is checked outside the transaction because bcrypt is
	// slow. The hash of a game never changes.
	game, err := getGame(ctx, s.q, gameID)
	if err != nil {
		return err
	}
	players, err := s.q.ListPlayers(ctx, gameID)
	if err != nil {
		return err
	}
	if isPlayer(players, userID) {
		return nil
	}
	if game.PasswordHash.Valid &&
		bcrypt.CompareHashAndPassword([]byte(game.PasswordHash.String), []byte(password)) != nil {
		return ErrWrongPassword
	}
	return s.addPlayer(ctx, gameID, userID)
}

// addPlayer adds the user to a waiting game that has room. It does nothing
// for a user who is already a player.
func (s *Games) addPlayer(ctx context.Context, gameID, userID uuid.UUID) error {
	return s.changed(gameID, s.inTx(ctx, func(q *sqlc.Queries) error {
		game, err := getGame(ctx, q, gameID)
		if err != nil {
			return err
		}
		players, err := q.ListPlayers(ctx, gameID)
		if err != nil {
			return err
		}
		switch {
		case isPlayer(players, userID):
			return nil
		case game.Status != string(domain.StatusWaiting):
			return ErrWrongStatus
		case game.MaxPlayers.Valid && int64(len(players)) >= game.MaxPlayers.Int64:
			return ErrGameFull
		}
		return q.AddPlayer(ctx, sqlc.AddPlayerParams{GameID: gameID, UserID: userID, Seat: nextSeat(players)})
	}))
}

// Start begins a waiting game and saves its initial state as version 1.
// Only the owner can start it.
func (s *Games) Start(ctx context.Context, gameID, userID uuid.UUID) error {
	return s.changed(gameID, s.inTx(ctx, func(q *sqlc.Queries) error {
		game, err := getGame(ctx, q, gameID)
		if err != nil {
			return err
		}
		if game.OwnerID != userID {
			return ErrForbidden
		}
		if game.Status != string(domain.StatusWaiting) {
			return ErrWrongStatus
		}
		players, err := q.ListPlayers(ctx, gameID)
		if err != nil {
			return err
		}
		if err := q.StartGame(ctx, gameID); err != nil {
			return err
		}
		ids := make([]uuid.UUID, len(players))
		for i, p := range players {
			ids[i] = p.UserID
			if _, err := q.AddUserStats(ctx, sqlc.AddUserStatsParams{UserID: p.UserID, GamesStarted: 1}); err != nil {
				return err
			}
		}
		m, err := decodeMap(game.Board)
		if err != nil {
			return err
		}
		first, err := s.engine.NewState(m, ids)
		if err != nil {
			return err
		}
		initial, err := json.Marshal(first)
		if err != nil {
			return err
		}
		_, err = q.SaveState(ctx, sqlc.SaveStateParams{
			GameID: gameID, Version: 1, ActorID: userID, Action: "start", State: string(initial),
		})
		return err
	}))
}

// Move is an action a player wants to take.
type Move struct {
	BaseVersion int64 // version of the state the player was looking at
	Action      string
	Params      json.RawMessage
}

// Act applies a move to a running game and saves the resulting state. It
// fails with ErrVersionConflict if the game moved on since BaseVersion,
// and with an engine error if the move is not allowed.
func (s *Games) Act(ctx context.Context, gameID, userID uuid.UUID, m Move) (domain.State, error) {
	var saved sqlc.GameState
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := requireRunningPlayer(ctx, q, gameID, userID); err != nil {
			return err
		}
		boardMap, latest, state, err := load(ctx, q, gameID)
		if err != nil {
			return err
		}
		if latest.Version != m.BaseVersion {
			return ErrVersionConflict
		}
		next, err := s.engine.Apply(boardMap, state, userID, m.Action, m.Params)
		if err != nil {
			return err
		}
		if err := recordStats(ctx, q, state, next); err != nil {
			return err
		}
		raw, err := json.Marshal(next)
		if err != nil {
			return err
		}
		saved, err = q.SaveState(ctx, sqlc.SaveStateParams{
			GameID: gameID, Version: latest.Version + 1, ActorID: userID, Action: m.Action, State: string(raw),
		})
		return err
	})
	if err != nil {
		return domain.State{}, err
	}
	return toState(saved), s.changed(gameID, nil)
}

// Options returns the actions the player can take in a running game, and
// the state version they belong to.
func (s *Games) Options(ctx context.Context, gameID, userID uuid.UUID) (int64, []engine.Option, error) {
	if err := requireRunningPlayer(ctx, s.q, gameID, userID); err != nil {
		return 0, nil, err
	}
	m, row, state, err := load(ctx, s.q, gameID)
	if err != nil {
		return 0, nil, err
	}
	return row.Version, s.engine.Options(m, state, userID), nil
}

// Get returns a game with its players.
func (s *Games) Get(ctx context.Context, gameID, userID uuid.UUID) (domain.GameDetail, error) {
	game, err := s.viewableGame(ctx, gameID, userID)
	if err != nil {
		return domain.GameDetail{}, err
	}
	rows, err := s.q.ListPlayerProfiles(ctx, gameID)
	if err != nil {
		return domain.GameDetail{}, err
	}
	detail := domain.GameDetail{Game: toGame(game), Players: make([]domain.Player, len(rows))}
	for i, r := range rows {
		detail.Players[i] = domain.Player{ID: r.ID, Username: r.Username, DisplayName: r.DisplayName, Seat: r.Seat}
		if r.ID == userID {
			detail.JoinCode = game.JoinCode.String
		}
	}
	return detail, nil
}

// StatesAfter returns the states newer than a version, oldest first. With
// a negative version it returns only the latest one.
func (s *Games) StatesAfter(ctx context.Context, gameID, userID uuid.UUID, version int64) ([]domain.State, error) {
	if _, err := s.viewableGame(ctx, gameID, userID); err != nil {
		return nil, err
	}
	if version < 0 {
		row, err := s.q.GetLatestState(ctx, gameID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return []domain.State{toState(row)}, nil
	}
	rows, err := s.q.ListStatesAfter(ctx, sqlc.ListStatesAfterParams{GameID: gameID, Version: version})
	if err != nil {
		return nil, err
	}
	states := make([]domain.State, len(rows))
	for i, row := range rows {
		states[i] = toState(row)
	}
	return states, nil
}

// recordStats adds what the players did between two states to their
// totals.
func recordStats(ctx context.Context, q *sqlc.Queries, before, after engine.State) error {
	for _, p := range after.Players {
		old := before.Player(p.ID)
		changed := false
		delta := func(stat string) int64 {
			n := p.Stats[stat]
			if old != nil {
				n -= old.Stats[stat]
			}
			changed = changed || n != 0
			return int64(n)
		}
		params := sqlc.AddUserStatsParams{
			UserID:           p.ID,
			DiceRolls:        delta(engine.StatDiceRolls),
			StartsPassed:     delta(engine.StatStartsPassed),
			PropertiesBought: delta(engine.StatPropertiesBought),
			AuctionsWon:      delta(engine.StatAuctionsWon),
			HousesBuilt:      delta(engine.StatHousesBuilt),
			RentPaid:         delta(engine.StatRentPaid),
			RentCollected:    delta(engine.StatRentCollected),
			TaxesPaid:        delta(engine.StatTaxesPaid),
			PrisonVisits:     delta(engine.StatPrisonVisits),
		}
		if !changed {
			continue
		}
		if _, err := q.AddUserStats(ctx, params); err != nil {
			return fmt.Errorf("record stats: %w", err)
		}
	}
	return nil
}

// Field returns the current values of one field of a game.
func (s *Games) Field(ctx context.Context, gameID, userID uuid.UUID, fieldID string) (engine.FieldInfo, error) {
	var none engine.FieldInfo
	game, err := s.viewableGame(ctx, gameID, userID)
	if err != nil {
		return none, err
	}
	m, err := decodeMap(game.Board)
	if err != nil {
		return none, err
	}
	state := engine.NewState(m, nil) // before the start
	if game.Status != string(domain.StatusWaiting) {
		if _, _, state, err = load(ctx, s.q, gameID); err != nil {
			return none, err
		}
	}
	info, ok, err := s.engine.Describe(m, state, fieldID)
	if err == nil && !ok {
		err = ErrNotFound
	}
	return info, err
}

// LoanQuote says what a loan would cost the user in a running game.
func (s *Games) LoanQuote(ctx context.Context, gameID, userID uuid.UUID, amount, rounds int) (loan.Quote, error) {
	if err := requireRunningPlayer(ctx, s.q, gameID, userID); err != nil {
		return loan.Quote{}, err
	}
	m, _, state, err := load(ctx, s.q, gameID)
	if err != nil {
		return loan.Quote{}, err
	}
	quote, err := s.engine.LoanQuote(m, state, userID, amount, rounds)
	if errors.Is(err, loan.ErrInvalid) {
		err = fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	return quote, err
}

// Board returns the map a game is played on, for drawing it. Private
// games only show it to their players.
func (s *Games) Board(ctx context.Context, gameID, userID uuid.UUID) (board.Map, error) {
	game, err := s.viewableGame(ctx, gameID, userID)
	if err != nil {
		return board.Map{}, err
	}
	return decodeMap(game.Board)
}

// load returns the map and the latest state of a running game.
func load(ctx context.Context, q *sqlc.Queries, gameID uuid.UUID) (board.Map, sqlc.GameState, engine.State, error) {
	var (
		m     board.Map
		row   sqlc.GameState
		state engine.State
	)
	game, err := getGame(ctx, q, gameID)
	if err != nil {
		return m, row, state, err
	}
	if m, err = decodeMap(game.Board); err != nil {
		return m, row, state, err
	}
	if row, err = q.GetLatestState(ctx, gameID); err != nil {
		return m, row, state, err
	}
	if err = json.Unmarshal([]byte(row.State), &state); err != nil {
		return m, row, state, fmt.Errorf("decode state: %w", err)
	}
	return m, row, state, nil
}

// Current returns the latest state of a started game, for players who
// rejoin.
func (s *Games) Current(ctx context.Context, gameID, userID uuid.UUID) (domain.State, error) {
	players, err := s.q.ListPlayers(ctx, gameID)
	if err != nil {
		return domain.State{}, err
	}
	if !isPlayer(players, userID) {
		return domain.State{}, ErrForbidden
	}
	state, err := s.q.GetLatestState(ctx, gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.State{}, ErrWrongStatus
	}
	if err != nil {
		return domain.State{}, err
	}
	return toState(state), nil
}

// Replay returns all states in order. Public games can be replayed by
// anyone, private games only by their players.
func (s *Games) Replay(ctx context.Context, gameID, userID uuid.UUID) ([]domain.State, error) {
	if _, err := s.viewableGame(ctx, gameID, userID); err != nil {
		return nil, err
	}
	rows, err := s.q.ListStates(ctx, gameID)
	if err != nil {
		return nil, err
	}
	states := make([]domain.State, len(rows))
	for i, row := range rows {
		states[i] = toState(row)
	}
	return states, nil
}

// Finish ends a running game and updates the stats of all its players.
func (s *Games) Finish(ctx context.Context, gameID, winnerID uuid.UUID) error {
	return s.changed(gameID, s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := requireRunningPlayer(ctx, q, gameID, winnerID); err != nil {
			return err
		}
		err := q.FinishGame(ctx, sqlc.FinishGameParams{
			ID:       gameID,
			WinnerID: uuid.NullUUID{UUID: winnerID, Valid: true},
		})
		if err != nil {
			return err
		}
		players, err := q.ListPlayers(ctx, gameID)
		if err != nil {
			return err
		}
		for _, p := range players {
			stats := sqlc.AddUserStatsParams{UserID: p.UserID, GamesPlayed: 1, GamesLost: 1}
			if p.UserID == winnerID {
				stats.GamesWon, stats.GamesLost = 1, 0
			}
			if _, err := q.AddUserStats(ctx, stats); err != nil {
				return err
			}
		}
		return nil
	}))
}

// Delete removes a game in any status, with its players and states. Only
// the owner can do that. The players keep their stats.
func (s *Games) Delete(ctx context.Context, gameID, userID uuid.UUID) error {
	return s.changed(gameID, s.inTx(ctx, func(q *sqlc.Queries) error {
		game, err := getGame(ctx, q, gameID)
		if err != nil {
			return err
		}
		if game.OwnerID != userID {
			return ErrForbidden
		}
		return q.DeleteGame(ctx, gameID)
	}))
}

// viewableGame returns a game if the user may watch it: anyone for public
// games, only players for private ones.
func (s *Games) viewableGame(ctx context.Context, gameID, userID uuid.UUID) (sqlc.Game, error) {
	game, err := getGame(ctx, s.q, gameID)
	if err != nil || !game.PasswordHash.Valid {
		return game, err
	}
	players, err := s.q.ListPlayers(ctx, gameID)
	if err != nil {
		return sqlc.Game{}, err
	}
	if !isPlayer(players, userID) {
		return sqlc.Game{}, ErrForbidden
	}
	return game, nil
}

// inTx runs fn in a transaction and commits if it succeeds.
func (s *Games) inTx(ctx context.Context, fn func(*sqlc.Queries) error) error {
	return inTx(ctx, s.db, s.q, fn)
}

func inTx(ctx context.Context, db *sql.DB, q *sqlc.Queries, fn func(*sqlc.Queries) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // no-op after a commit

	if err := fn(q.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

func getGame(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (sqlc.Game, error) {
	game, err := q.GetGame(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return sqlc.Game{}, ErrNotFound
	}
	return game, err
}

func requireRunningPlayer(ctx context.Context, q *sqlc.Queries, gameID, userID uuid.UUID) error {
	game, err := getGame(ctx, q, gameID)
	if err != nil {
		return err
	}
	if game.Status != string(domain.StatusRunning) {
		return ErrWrongStatus
	}
	players, err := q.ListPlayers(ctx, gameID)
	if err != nil {
		return err
	}
	if !isPlayer(players, userID) {
		return ErrForbidden
	}
	return nil
}

// nextSeat is the seat after the last one. players are in seat order.
func nextSeat(players []sqlc.GamePlayer) int64 {
	if len(players) == 0 {
		return 1
	}
	return players[len(players)-1].Seat + 1
}

func isPlayer(players []sqlc.GamePlayer, userID uuid.UUID) bool {
	return slices.ContainsFunc(players, func(p sqlc.GamePlayer) bool { return p.UserID == userID })
}

func toGame(g sqlc.Game) domain.Game {
	var mapID *uuid.UUID
	if g.MapID.Valid {
		mapID = &g.MapID.UUID
	}
	var winnerID *uuid.UUID
	if g.WinnerID.Valid {
		winnerID = &g.WinnerID.UUID
	}
	return domain.Game{
		WinnerID:   winnerID,
		MapID:      mapID,
		ID:         g.ID,
		Name:       g.Name,
		OwnerID:    g.OwnerID,
		Private:    g.PasswordHash.Valid,
		MaxPlayers: int(g.MaxPlayers.Int64),
		Status:     domain.GameStatus(g.Status),
		CreatedAt:  g.CreatedAt,
	}
}

func toGames(rows []sqlc.Game) []domain.Game {
	games := make([]domain.Game, len(rows))
	for i, row := range rows {
		games[i] = toGame(row)
	}
	return games
}

func toState(s sqlc.GameState) domain.State {
	return domain.State{
		Version:   s.Version,
		ActorID:   s.ActorID,
		Action:    s.Action,
		Data:      json.RawMessage(s.State),
		CreatedAt: s.CreatedAt,
	}
}
