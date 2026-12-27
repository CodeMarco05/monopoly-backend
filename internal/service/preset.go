package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
	"github.com/CodeMarco05/monopoly-backend/internal/board"
)

// systemUser owns the preset maps. Nobody can log in as it, so they are
// read only.
var systemUser = uuid.Nil

// SeedPresets stores the built-in maps as public maps, or updates them.
func (s *Maps) SeedPresets(ctx context.Context) error {
	presets, err := board.Presets()
	if err != nil {
		return fmt.Errorf("load presets: %w", err)
	}
	if err := s.q.CreateSystemUser(ctx, systemUser); err != nil {
		return fmt.Errorf("create system user: %w", err)
	}
	for _, p := range presets {
		def, err := json.Marshal(p.Map)
		if err != nil {
			return err
		}
		err = s.q.UpsertPresetMap(ctx, sqlc.UpsertPresetMapParams{
			ID: p.ID, OwnerID: systemUser, Name: p.Name, Definition: string(def),
		})
		if err != nil {
			return fmt.Errorf("save preset %q: %w", p.Name, err)
		}
	}
	return nil
}
