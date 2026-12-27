// Package handler contains the HTTP handlers. They decode requests,
// call services and encode responses.
package handler

import "net/http"

// Health reports that the server is up.
func Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
