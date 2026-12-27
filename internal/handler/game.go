package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

// Finishing a game has no endpoint on purpose: only the server may decide
// who won.

// ListGames returns the games that wait for players.
func (a *API) ListGames(w http.ResponseWriter, r *http.Request) {
	games, err := a.Games.ListOpen(r.Context())
	respond(w, http.StatusOK, games, err)
}

// ListMyGames returns the games of the user.
func (a *API) ListMyGames(w http.ResponseWriter, r *http.Request) {
	games, err := a.Games.ListMine(r.Context(), identity(r).ID)
	respond(w, http.StatusOK, games, err)
}

// CreateGame opens a new game.
func (a *API) CreateGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string          `json:"name"`
		MapID      uuid.UUID       `json:"map_id"`
		Password   string          `json:"password"`
		MaxPlayers int             `json:"max_players"`
		Settings   json.RawMessage `json:"settings"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	game, err := a.Games.Create(r.Context(), identity(r).ID, service.NewGame{
		Name: req.Name, MapID: req.MapID, Password: req.Password,
		MaxPlayers: req.MaxPlayers, Settings: req.Settings,
	})
	respond(w, http.StatusCreated, game, err)
}

// GameSettings describes what can be set for a new game. With ?map_id the
// defaults are the preset of that map.
func (a *API) GameSettings(w http.ResponseWriter, r *http.Request) {
	settings := board.DefaultSettings()
	if raw := r.URL.Query().Get("map_id"); raw != "" {
		mapID, err := uuid.Parse(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "map_id is not a UUID")
			return
		}
		m, err := a.Maps.Get(r.Context(), mapID, identity(r).ID)
		if err != nil {
			respond(w, http.StatusOK, nil, err)
			return
		}
		settings = m.Definition.Settings
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings.Specs()})
}

// GetGame returns a game with its players.
func (a *API) GetGame(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		game, err := a.Games.Get(r.Context(), id, identity(r).ID)
		respond(w, http.StatusOK, game, err)
	}
}

// JoinGame adds the user to a game.
func (a *API) JoinGame(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	// Public games can be joined without a body.
	if r.ContentLength != 0 && !decodeBody(w, r, &req) {
		return
	}
	respond(w, http.StatusNoContent, nil, a.Games.Join(r.Context(), id, identity(r).ID, req.Password))
}

// GetInvite describes the game behind a join code.
func (a *API) GetInvite(w http.ResponseWriter, r *http.Request) {
	invite, err := a.Games.Invite(r.Context(), r.PathValue("code"))
	respond(w, http.StatusOK, invite, err)
}

// JoinByCode adds the user to the game behind a join code.
func (a *API) JoinByCode(w http.ResponseWriter, r *http.Request) {
	game, err := a.Games.JoinByCode(r.Context(), r.PathValue("code"), identity(r).ID)
	respond(w, http.StatusOK, game, err)
}

// NewJoinCode replaces the join code of a game.
func (a *API) NewJoinCode(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		code, err := a.Games.NewCode(r.Context(), id, identity(r).ID)
		respond(w, http.StatusOK, map[string]string{"join_code": code}, err)
	}
}

// StartGame begins a game.
func (a *API) StartGame(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		respond(w, http.StatusNoContent, nil, a.Games.Start(r.Context(), id, identity(r).ID))
	}
}

// DeleteGame closes a game for good.
func (a *API) DeleteGame(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		respond(w, http.StatusNoContent, nil, a.Games.Delete(r.Context(), id, identity(r).ID))
	}
}

// GameState returns the current state to a player.
func (a *API) GameState(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		state, err := a.Games.Current(r.Context(), id, identity(r).ID)
		respond(w, http.StatusOK, state, err)
	}
}

// GameOptions returns what the user can do now.
func (a *API) GameOptions(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		version, options, err := a.Games.Options(r.Context(), id, identity(r).ID)
		respond(w, http.StatusOK, map[string]any{"version": version, "options": options}, err)
	}
}

// GameAction performs a move.
func (a *API) GameAction(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		BaseVersion int64           `json:"base_version"`
		Action      string          `json:"action"`
		Params      json.RawMessage `json:"params"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	state, err := a.Games.Act(r.Context(), id, identity(r).ID, service.Move{
		BaseVersion: req.BaseVersion, Action: req.Action, Params: req.Params,
	})
	respond(w, http.StatusOK, state, err)
}

// GameBoard returns the map of a game.
func (a *API) GameBoard(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		board, err := a.Games.Board(r.Context(), id, identity(r).ID)
		respond(w, http.StatusOK, board, err)
	}
}

// GameField returns the current values of one field.
func (a *API) GameField(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		field, err := a.Games.Field(r.Context(), id, identity(r).ID, r.PathValue("field"))
		respond(w, http.StatusOK, field, err)
	}
}

// GameLoanQuote says what a loan would cost the user right now.
func (a *API) GameLoanQuote(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	amount, errAmount := strconv.Atoi(r.URL.Query().Get("amount"))
	rounds, errRounds := strconv.Atoi(r.URL.Query().Get("rounds"))
	if errAmount != nil || errRounds != nil {
		writeError(w, http.StatusBadRequest, "amount and rounds must be whole numbers")
		return
	}
	quote, err := a.Games.LoanQuote(r.Context(), id, identity(r).ID, amount, rounds)
	respond(w, http.StatusOK, quote, err)
}

// GameRanking returns why the players ranked as they did, move by move.
func (a *API) GameRanking(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		ranking, err := a.Games.Ranking(r.Context(), id, identity(r).ID)
		respond(w, http.StatusOK, ranking, err)
	}
}

// GameReplay returns all states of a game.
func (a *API) GameReplay(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		states, err := a.Games.Replay(r.Context(), id, identity(r).ID)
		respond(w, http.StatusOK, states, err)
	}
}
