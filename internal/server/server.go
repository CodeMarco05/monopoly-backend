// Package server builds the HTTP server and wires up its routes.
package server

import (
	"net/http"
	"time"

	"github.com/CodeMarco05/monopoly-backend/internal/config"
	"github.com/CodeMarco05/monopoly-backend/internal/handler"
)

// New returns a configured HTTP server.
// extra are further routes, which need a login like the others.
func New(cfg config.Config, api *handler.API, extra ...map[string]http.HandlerFunc) *http.Server {
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           logRequests(cors(cfg.CORSOrigins, routes(api, extra...))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	// Shutdown waits for open requests, so event streams have to end.
	srv.RegisterOnShutdown(api.Hub.Close)
	return srv
}
