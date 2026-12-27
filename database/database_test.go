package database

import (
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
)

func TestUsersAndStats(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "nested dir", "test.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	q := sqlc.New(db)
	id := uuid.New()

	// A second login updates the profile and keeps the stats.
	for _, name := range []string{"old", "new"} {
		user, err := q.UpsertUser(ctx, sqlc.UpsertUserParams{ID: id, Username: name})
		if err != nil {
			t.Fatal(err)
		}
		if user.ID != id || user.Username != name {
			t.Fatalf("got user %v %q, want %v %q", user.ID, user.Username, id, name)
		}
		if _, err := q.AddUserStats(ctx, sqlc.AddUserStatsParams{UserID: id, GamesPlayed: 1, GamesLost: 1}); err != nil {
			t.Fatal(err)
		}
	}

	// Reopening a migrated database must keep the data.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q = sqlc.New(db)

	stats, err := q.GetUserStats(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if stats.GamesPlayed != 2 || stats.GamesLost != 2 || stats.GamesWon != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	if err := q.DeleteUser(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GetUserStats(ctx, id); err == nil {
		t.Fatal("stats still exist after deleting the user")
	}
}
