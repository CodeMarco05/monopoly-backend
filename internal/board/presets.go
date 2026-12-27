package board

import (
	"embed"
	"encoding/json"

	"github.com/google/uuid"
)

//go:embed presets/*.json
var presetFiles embed.FS

// Preset is a map that comes with the server.
type Preset struct {
	ID   uuid.UUID // fixed, so that games and clients can rely on it
	Name string
	Map  Map
}

// Presets returns the built-in maps. To add one, put its definition into
// the presets directory and list it here.
func Presets() ([]Preset, error) {
	list := []struct{ id, file, name string }{
		{"00000000-0000-4000-8000-000000000001", "village", "Village (small)"},
		{"00000000-0000-4000-8000-000000000002", "metropolis", "Metropolis (large)"},
		{"00000000-0000-4000-8000-000000000003", "oasis", "Oasis (crossings)"},
		{"00000000-0000-4000-8000-000000000004", "canals", "Canals (figure eight)"},
		{"00000000-0000-4000-8000-000000000005", "honeycomb", "Honeycomb (hexagons)"},
		{"00000000-0000-4000-8000-000000000006", "speedway", "Speedway (pit lane)"},
		{"00000000-0000-4000-8000-000000000007", "islands", "Islands (bridges)"},
	}
	presets := make([]Preset, len(list))
	for i, p := range list {
		raw, err := presetFiles.ReadFile("presets/" + p.file + ".json")
		if err != nil {
			return nil, err
		}
		presets[i] = Preset{ID: uuid.MustParse(p.id), Name: p.name}
		if err := json.Unmarshal(raw, &presets[i].Map); err != nil {
			return nil, err
		}
	}
	return presets, nil
}
