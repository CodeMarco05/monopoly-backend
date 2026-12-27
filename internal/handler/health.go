// Package handler contains the HTTP handlers. They decode requests,
// call services and encode responses.
package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Health reports that the server is up.
func Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		slog.Error("write health response", "error", err)
	}
}
