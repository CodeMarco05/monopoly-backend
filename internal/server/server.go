// Package server builds the HTTP server and wires up its routes.
package server

import (
	"net/http"
	"time"

	"github.com/CodeMarco05/monopoly-backend/internal/config"
)

// New returns a configured HTTP server.
func New(cfg config.Config) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
