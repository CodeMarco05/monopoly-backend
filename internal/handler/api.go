package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/auth"
	"github.com/CodeMarco05/monopoly-backend/internal/engine"
	"github.com/CodeMarco05/monopoly-backend/internal/live"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

// maxBody limits request bodies. Large maps need a few megabytes.
const maxBody = 8 << 20

// Authenticator checks bearer tokens. auth.OIDC implements it.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (auth.Identity, error)
	Profile(ctx context.Context, token string, id uuid.UUID) (auth.Profile, error)
}

// API serves the endpoints that need a logged in user.
type API struct {
	Auth  Authenticator
	Users *service.Users
	Maps  *service.Maps
	Games *service.Games
	Hub   *live.Hub
}

type identityKey struct{}

func identity(r *http.Request) auth.Identity {
	id, _ := r.Context().Value(identityKey{}).(auth.Identity)
	return id
}

// Require lets only requests with a valid access token through.
func (a *API) Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || token == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		id, err := a.Auth.Authenticate(r.Context(), token)
		if err != nil {
			slog.Debug("rejected token", "error", err)
			w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}
		err = a.Users.Sync(r.Context(), id.ID, func(ctx context.Context) (string, string, error) {
			p, err := a.Auth.Profile(ctx, token, id.ID)
			return p.Username, p.DisplayName, err
		})
		if err != nil {
			slog.Error("sync user", "error", err)
			writeError(w, http.StatusBadGateway, "could not load your profile")
			return
		}
		// The request log picks up who it was.
		if rec, ok := w.(interface{ SetUser(string) }); ok {
			rec.SetUser(id.ID.String())
		}
		next(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, id)))
	}
}

// decodeBody reads a JSON request body into v.
func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// pathID reads the {id} of the route.
func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return uuid.Nil, false
	}
	return id, true
}

// statusOf maps the errors of the services to HTTP.
var statusOf = []struct {
	err    error
	status int
}{
	{service.ErrNotFound, http.StatusNotFound},
	{service.ErrInvalidInput, http.StatusBadRequest},
	{engine.ErrInvalidMove, http.StatusBadRequest},
	{service.ErrWrongPassword, http.StatusForbidden},
	{service.ErrForbidden, http.StatusForbidden},
	{service.ErrGameFull, http.StatusConflict},
	{service.ErrWrongStatus, http.StatusConflict},
	{service.ErrVersionConflict, http.StatusConflict},
	{engine.ErrNotAvailable, http.StatusConflict},
}

// respond writes the result of a service call.
func respond(w http.ResponseWriter, status int, body any, err error) {
	if err != nil {
		for _, s := range statusOf {
			if errors.Is(err, s.err) {
				writeError(w, s.status, err.Error())
				return
			}
		}
		slog.Error("request failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	writeJSON(w, status, body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
