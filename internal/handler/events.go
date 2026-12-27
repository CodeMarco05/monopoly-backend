package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/domain"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

const (
	heartbeat    = 25 * time.Second
	writeTimeout = 10 * time.Second
)

// GameEvents streams a game as server-sent events:
//
//   - "game": the game and its players, when they change
//   - "state": every new state, with the version as event ID
//   - "options": what the user can do, after new states
//   - "deleted": the game is gone, and the stream ends
//
// A client that reconnects sends Last-Event-ID and gets what it missed.
// The stream ends when the access token expires.
func (a *API) GameEvents(w http.ResponseWriter, r *http.Request) {
	gameID, ok := pathID(w, r)
	if !ok {
		return
	}
	user := identity(r)

	// Subscribe before the first read so that no change gets lost.
	changed, cancel := a.Hub.Subscribe(gameID)
	defer cancel()

	// Check access while a normal error response is still possible.
	if _, err := a.Games.Get(r.Context(), gameID, user.ID); err != nil {
		respond(w, http.StatusOK, nil, err)
		return
	}

	s := &stream{api: a, w: w, rc: http.NewResponseController(w), gameID: gameID, userID: user.ID, version: -1}
	if last, err := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64); err == nil && last >= 0 {
		s.version = last
	}
	// The stream stays open longer than the server's timeouts allow.
	if err := s.rc.SetReadDeadline(time.Time{}); err != nil {
		respond(w, http.StatusOK, nil, fmt.Errorf("streaming: %w", err))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no") // no buffering in nginx

	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	expired := time.NewTimer(time.Until(user.Expires))
	defer expired.Stop()

	err := s.update(r)
	for err == nil {
		select {
		case <-r.Context().Done():
			return
		case <-a.Hub.Done():
			return
		case <-expired.C:
			return
		case <-ticker.C:
			err = s.write(": ping\n\n")
		case <-changed:
			err = s.update(r)
		}
	}
	if errors.Is(err, service.ErrNotFound) {
		err = s.write("event: deleted\ndata: {}\n\n")
		if err == nil {
			return
		}
	}
	if r.Context().Err() == nil {
		slog.Warn("event stream ended", "game", gameID, "error", err)
	}
}

type stream struct {
	api            *API
	w              http.ResponseWriter
	rc             *http.ResponseController
	gameID, userID uuid.UUID
	version        int64  // latest state sent, -1 for none
	game           []byte // latest game event sent
}

// update sends everything the client has not seen yet.
func (s *stream) update(r *http.Request) error {
	game, err := s.api.Games.Get(r.Context(), s.gameID, s.userID)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(game)
	if err != nil {
		return err
	}
	if !bytes.Equal(raw, s.game) {
		s.game = raw
		if err := s.write("event: game\ndata: %s\n\n", raw); err != nil {
			return err
		}
	}

	states, err := s.api.Games.StatesAfter(r.Context(), s.gameID, s.userID, s.version)
	if err != nil {
		return err
	}
	for _, state := range states {
		raw, err := json.Marshal(state)
		if err != nil {
			return err
		}
		if err := s.write("id: %d\nevent: state\ndata: %s\n\n", state.Version, raw); err != nil {
			return err
		}
		s.version = state.Version
	}
	if len(states) == 0 || game.Status != domain.StatusRunning {
		return nil
	}

	version, options, err := s.api.Games.Options(r.Context(), s.gameID, s.userID)
	// Spectators have no options, and the game may just have ended.
	if errors.Is(err, service.ErrForbidden) || errors.Is(err, service.ErrWrongStatus) {
		return nil
	}
	if err != nil {
		return err
	}
	raw, err = json.Marshal(map[string]any{"version": version, "options": options})
	if err != nil {
		return err
	}
	return s.write("event: options\ndata: %s\n\n", raw)
}

// write sends one message. Clients that do not read are dropped.
func (s *stream) write(format string, args ...any) error {
	if err := s.rc.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, format, args...); err != nil {
		return err
	}
	return s.rc.Flush()
}
