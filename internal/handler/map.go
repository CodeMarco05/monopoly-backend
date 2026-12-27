package handler

import (
	"net/http"

	"github.com/CodeMarco05/monopoly-backend/internal/board"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

// FieldTypes returns the field types and default settings for the editor.
func (a *API) FieldTypes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"field_types":      board.Types(),
		"default_settings": board.DefaultSettings(),
	})
}

// ListMaps returns public maps and the user's own.
func (a *API) ListMaps(w http.ResponseWriter, r *http.Request) {
	maps, err := a.Maps.List(r.Context(), identity(r).ID)
	respond(w, http.StatusOK, maps, err)
}

// GetMap returns one map with its definition.
func (a *API) GetMap(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		m, err := a.Maps.Get(r.Context(), id, identity(r).ID)
		respond(w, http.StatusOK, m, err)
	}
}

type mapRequest struct {
	Name       string    `json:"name"`
	Public     bool      `json:"public"`
	Definition board.Map `json:"definition"`
}

func decodeMapRequest(w http.ResponseWriter, r *http.Request) (service.MapInput, bool) {
	req := mapRequest{Definition: board.Map{Settings: board.DefaultSettings()}}
	ok := decodeBody(w, r, &req)
	return service.MapInput{Name: req.Name, Public: req.Public, Definition: req.Definition}, ok
}

// CreateMap saves a new map.
func (a *API) CreateMap(w http.ResponseWriter, r *http.Request) {
	if in, ok := decodeMapRequest(w, r); ok {
		m, err := a.Maps.Create(r.Context(), identity(r).ID, in)
		respond(w, http.StatusCreated, m, err)
	}
}

// UpdateMap replaces a map of the user.
func (a *API) UpdateMap(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if in, ok := decodeMapRequest(w, r); ok {
		m, err := a.Maps.Update(r.Context(), id, identity(r).ID, in)
		respond(w, http.StatusOK, m, err)
	}
}

// DeleteMap removes a map of the user.
func (a *API) DeleteMap(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		respond(w, http.StatusNoContent, nil, a.Maps.Delete(r.Context(), id, identity(r).ID))
	}
}
