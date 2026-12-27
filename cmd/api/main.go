// Command api starts the HTTP server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CodeMarco05/monopoly-backend/database"
	"github.com/CodeMarco05/monopoly-backend/internal/auth"
	"github.com/CodeMarco05/monopoly-backend/internal/config"
	"github.com/CodeMarco05/monopoly-backend/internal/handler"
	"github.com/CodeMarco05/monopoly-backend/internal/live"
	"github.com/CodeMarco05/monopoly-backend/internal/logging"
	"github.com/CodeMarco05/monopoly-backend/internal/server"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

func main() {
	cfg := config.Load()
	closeLog, err := logging.Setup(logging.Config{Level: cfg.LogLevel, Format: cfg.LogFormat, File: cfg.LogFile})
	if err != nil {
		slog.Error("set up logging", "error", err)
		os.Exit(1)
	}

	// Log the error before the file is closed, so that it ends up there.
	code := 0
	if err := run(cfg); err != nil {
		slog.Error("server failed", "error", err)
		code = 1
	}
	_ = closeLog()
	os.Exit(code)
}

func run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Every login goes through the identity provider, also in development.
	if cfg.OIDCIssuer == "" || cfg.OIDCAudience == "" {
		return errors.New("OIDC_ISSUER and OIDC_AUDIENCE must be set")
	}
	oidc, err := auth.NewOIDC(ctx, cfg.OIDCIssuer, cfg.OIDCAudience)
	if err != nil {
		return err
	}

	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	slog.Info("database ready", "path", cfg.DatabasePath)

	maps := service.NewMaps(db)
	if err := maps.SeedPresets(ctx); err != nil {
		return err
	}

	hub := live.NewHub()
	games := service.NewGames(db)
	games.OnChange = hub.Publish
	api := &handler.API{
		Auth:  oidc,
		Users: service.NewUsers(db),
		Maps:  maps,
		Games: games,
		Hub:   hub,
	}
	botRoutes, stopBots, err := addBots(ctx, db, games)
	if err != nil {
		return err
	}
	defer stopBots()

	srv := server.New(cfg, api, botRoutes)

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
