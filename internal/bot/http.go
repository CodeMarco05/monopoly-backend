package bot

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/handler"
)

// Routes are the endpoints for managing bots. They need a login.
func (r *Runner) Routes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET /bots":                     r.list,
		"POST /games/{id}/bots":         r.add,
		"DELETE /games/{id}/bots/{bot}": r.remove,
	}
}

func (r *Runner) list(w http.ResponseWriter, _ *http.Request) {
	handler.Respond(w, http.StatusOK, Profiles, nil)
}

// add seats a free bot of the wanted personality. Only the owner can.
func (r *Runner) add(w http.ResponseWriter, req *http.Request) {
	gameID, err := uuid.Parse(req.PathValue("id"))
	if err != nil {
		handler.Respond(w, 0, nil, handler.ErrNoSuchGame)
		return
	}
	var body struct {
		Personality string `json:"personality"`
	}
	if !handler.DecodeBody(w, req, &body) {
		return
	}
	wanted, ok := profile(body.Personality)
	if !ok {
		handler.Respond(w, 0, nil, handler.ErrBadInput)
		return
	}
	game, err := r.games.Get(req.Context(), gameID, handler.UserID(req))
	if err != nil {
		handler.Respond(w, 0, nil, err)
		return
	}
	seated := map[uuid.UUID]bool{}
	for _, p := range game.Players {
		seated[p.ID] = true
	}
	for _, p := range players() {
		if p.Profile.Key == wanted.Key && !seated[p.ID] {
			err := r.games.Seat(req.Context(), gameID, handler.UserID(req), p.ID)
			handler.Respond(w, http.StatusCreated, map[string]any{"id": p.ID}, err)
			return
		}
	}
	handler.Respond(w, 0, nil, handler.ErrBadInput)
}

func (r *Runner) remove(w http.ResponseWriter, req *http.Request) {
	gameID, errGame := uuid.Parse(req.PathValue("id"))
	botID, errBot := uuid.Parse(req.PathValue("bot"))
	if _, isBot := r.bots[botID]; errGame != nil || errBot != nil || !isBot {
		handler.Respond(w, 0, nil, handler.ErrNoSuchGame)
		return
	}
	handler.Respond(w, http.StatusNoContent, nil, r.games.Unseat(req.Context(), gameID, handler.UserID(req), botID))
}
