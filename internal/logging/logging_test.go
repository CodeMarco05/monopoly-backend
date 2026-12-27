package logging

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	previous := slog.Default()
	defer slog.SetDefault(previous)

	for _, format := range []string{"pretty", "json"} {
		path := filepath.Join(t.TempDir(), "logs", "server.log")
		closeLog, err := Setup(Config{Level: "warn", Format: format, File: path})
		if err != nil {
			t.Fatal(err)
		}
		slog.Info("hidden")
		slog.Warn("shown", "key", "value")
		if err := closeLog(); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		out := string(raw)
		if strings.Contains(out, "hidden") || !strings.Contains(out, "shown") || strings.Contains(out, "\x1b") {
			t.Fatalf("%s: unexpected log: %q", format, out)
		}
		if got := json.Valid(raw); got != (format == "json") {
			t.Fatalf("%s: valid JSON = %v: %q", format, got, out)
		}
	}

	for _, bad := range []Config{{Level: "loud", Format: "json"}, {Level: "info", Format: "xml"}} {
		if _, err := Setup(bad); err == nil {
			t.Errorf("%+v: no error", bad)
		}
	}
}
