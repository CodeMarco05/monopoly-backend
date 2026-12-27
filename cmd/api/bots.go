package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/internal/bot"
	"github.com/CodeMarco05/monopoly-backend/internal/service"
)

// addBots wires the computer players into the server. To remove them, see
// internal/bot/README.md.
func addBots(ctx context.Context, db *sql.DB, games *service.Games) (map[string]http.HandlerFunc, func(), error) {
	delay := 1500 * time.Millisecond
	if raw := os.Getenv("BOT_DELAY"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d < 0 {
			return nil, nil, fmt.Errorf("BOT_DELAY %q: use a duration like 1s or 500ms", raw)
		}
		delay = d
	}
	runner, err := bot.NewRunner(ctx, db, games, delay)
	if err != nil {
		return nil, nil, err
	}
	notify := games.OnChange
	games.OnChange = func(id uuid.UUID) {
		if notify != nil {
			notify(id)
		}
		runner.Notify(id)
	}
	if err := runner.Resume(ctx); err != nil {
		return nil, nil, err
	}
	return runner.Routes(), runner.Close, nil
}
