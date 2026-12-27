package server

import (
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// logRequests logs every request once it is done. It never logs headers or
// bodies, which carry tokens and passwords.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		level := slog.LevelInfo
		switch {
		case rec.status >= http.StatusInternalServerError:
			level = slog.LevelError
		case r.URL.Path == "/health":
			level = slog.LevelDebug
		}
		attrs := []slog.Attr{
			slog.String("method", r.Method),
			slog.String("path", loggedPath(r.URL.Path)),
			slog.Int("status", rec.status),
			slog.Duration("duration", time.Since(start)),
			slog.String("remote", r.RemoteAddr),
		}
		if rec.user != "" {
			attrs = append(attrs, slog.String("user", rec.user))
		}
		slog.LogAttrs(r.Context(), level, "request", attrs...)
	})
}

// recorder remembers what the handler did.
type recorder struct {
	http.ResponseWriter
	status int
	user   string
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// SetUser is called once the user is known.
func (r *recorder) SetUser(id string) { r.user = id }

// Unwrap lets http.ResponseController flush event streams.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// loggedPath hides join codes, which give access to games.
func loggedPath(path string) string {
	if strings.HasPrefix(path, "/join/") {
		return "/join/***"
	}
	return path
}
