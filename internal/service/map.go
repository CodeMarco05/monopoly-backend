package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// Maps manages the maps users build.
type Maps struct {
	q *sqlc.Queries
}

// NewMaps returns a map service backed by db.
func NewMaps(db *sql.DB) *Maps {
	return &Maps{q: sqlc.New(db)}
}

// MapInput is what the editor saves.
type MapInput struct {
	Name       string
	Public     bool
	Definition board.Map
}

// Map is a stored map. Problems lists why it cannot be played yet.
type Map struct {
	ID         uuid.UUID `json:"id"`
	OwnerID    uuid.UUID `json:"owner_id"`
	Name       string    `json:"name"`
	Public     bool      `json:"public"`
	Definition board.Map `json:"definition"`
	Problems   []string  `json:"problems"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Create stores a new map. Unfinished maps can be saved as long as they
// are private.
func (s *Maps) Create(ctx context.Context, ownerID uuid.UUID, in MapInput) (Map, error) {
	name, def, err := checkMap(in)
	if err != nil {
		return Map{}, err
	}
	row, err := s.q.CreateMap(ctx, sqlc.CreateMapParams{
		ID: uuid.New(), OwnerID: ownerID, Name: name, Public: in.Public, Definition: def,
	})
	if err != nil {
		return Map{}, fmt.Errorf("create map: %w", err)
	}
	return toMap(row)
}

// Update replaces a map. Only its owner can do that. Games that already
// exist keep the version they were created with.
func (s *Maps) Update(ctx context.Context, id, ownerID uuid.UUID, in MapInput) (Map, error) {
	name, def, err := checkMap(in)
	if err != nil {
		return Map{}, err
	}
	row, err := s.q.UpdateMap(ctx, sqlc.UpdateMapParams{
		ID: id, OwnerID: ownerID, Name: name, Public: in.Public, Definition: def,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Map{}, ErrNotFound
	}
	if err != nil {
		return Map{}, fmt.Errorf("update map: %w", err)
	}
	return toMap(row)
}

// Get returns a map that is public or belongs to the user.
func (s *Maps) Get(ctx context.Context, id, userID uuid.UUID) (Map, error) {
	row, err := getVisibleMap(ctx, s.q, id, userID)
	if err != nil {
		return Map{}, err
	}
	return toMap(row)
}

// List returns public maps and the user's own, without their definitions.
func (s *Maps) List(ctx context.Context, userID uuid.UUID) ([]sqlc.ListVisibleMapsRow, error) {
	return s.q.ListVisibleMaps(ctx, userID)
}

// Delete removes a map of the user.
func (s *Maps) Delete(ctx context.Context, id, ownerID uuid.UUID) error {
	n, err := s.q.DeleteMap(ctx, sqlc.DeleteMapParams{ID: id, OwnerID: ownerID})
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func checkMap(in MapInput) (name, definition string, err error) {
	name = strings.TrimSpace(in.Name)
	if name == "" {
		return "", "", fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if len(in.Definition.Fields) > board.MaxFields || len(in.Definition.Connections) > board.MaxConnections {
		return "", "", fmt.Errorf("%w: map is too large", ErrInvalidInput)
	}
	if problems := in.Definition.Validate(); in.Public && len(problems) > 0 {
		return "", "", fmt.Errorf("%w: a public map must be playable: %s", ErrInvalidInput, strings.Join(problems, "; "))
	}
	raw, err := json.Marshal(in.Definition)
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	return name, string(raw), nil
}

func getVisibleMap(ctx context.Context, q *sqlc.Queries, id, userID uuid.UUID) (sqlc.Map, error) {
	row, err := q.GetMap(ctx, id)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !row.Public && row.OwnerID != userID {
		return sqlc.Map{}, ErrNotFound
	}
	return row, err
}

func decodeMap(definition string) (board.Map, error) {
	var m board.Map
	if err := json.Unmarshal([]byte(definition), &m); err != nil {
		return m, fmt.Errorf("decode map: %w", err)
	}
	return m, nil
}

func toMap(row sqlc.Map) (Map, error) {
	def, err := decodeMap(row.Definition)
	if err != nil {
		return Map{}, err
	}
	return Map{
		ID: row.ID, OwnerID: row.OwnerID, Name: row.Name, Public: row.Public,
		Definition: def, Problems: append([]string{}, def.Validate()...), UpdatedAt: row.UpdatedAt,
	}, nil
}
