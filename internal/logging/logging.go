// Package logging sets up the application's logger. All code logs through
// log/slog, and so does the standard library's log package.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lmittmann/tint"
)

// Config says how and where to log.
type Config struct {
	Level  string // debug, info, warn or error
	Format string // pretty or json
	File   string // also append to this file, empty for none
}

// Setup makes a logger for stdout and, if configured, a file the default.
// Call close before the program ends.
func Setup(cfg Config) (close func() error, err error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		return nil, fmt.Errorf("LOG_LEVEL %q: use debug, info, warn or error", cfg.Level)
	}
	format := strings.ToLower(cfg.Format)
	if format != "pretty" && format != "json" {
		return nil, fmt.Errorf("LOG_FORMAT %q: use pretty or json", cfg.Format)
	}

	handler := newHandler(os.Stdout, format, level, useColor())
	close = func() error { return nil }

	if cfg.File != "" {
		if err := os.MkdirAll(filepath.Dir(cfg.File), 0o750); err != nil {
			return nil, fmt.Errorf("create log directory: %w", err)
		}
		file, err := os.OpenFile(cfg.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return nil, fmt.Errorf("open log file: %w", err)
		}
		// Color codes would only clutter a file.
		handler = slog.NewMultiHandler(handler, newHandler(file, format, level, false))
		close = file.Close
	}

	slog.SetDefault(slog.New(handler))
	return close, nil
}

func newHandler(w io.Writer, format string, level slog.Level, color bool) slog.Handler {
	if format == "json" {
		return slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	}
	return tint.NewHandler(w, &tint.Options{Level: level, TimeFormat: time.DateTime, NoColor: !color})
}

// useColor reports whether stdout is a terminal and NO_COLOR is unset.
func useColor() bool {
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("NO_COLOR") == ""
}
