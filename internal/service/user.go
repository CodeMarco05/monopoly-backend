package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
)

// profileTTL is how long a profile is used before it is fetched again.
const profileTTL = 10 * time.Minute

// Users keeps the local copy of the users.
type Users struct {
	q *sqlc.Queries

	mu     sync.Mutex
	synced map[uuid.UUID]time.Time
}

// NewUsers returns a user service backed by db.
func NewUsers(db *sql.DB) *Users {
	return &Users{q: sqlc.New(db), synced: map[uuid.UUID]time.Time{}}
}

// Me is a user with their stats.
type Me struct {
	User  sqlc.User     `json:"user"`
	Stats sqlc.UserStat `json:"stats"`
}

// Sync makes sure a logged in user exists. fetch loads the profile from
// the identity provider. If it fails for a known user, the stored profile
// stays in use.
func (s *Users) Sync(ctx context.Context, id uuid.UUID, fetch func(context.Context) (username, displayName string, err error)) error {
	s.mu.Lock()
	fresh := time.Since(s.synced[id]) < profileTTL
	s.mu.Unlock()
	if fresh {
		return nil
	}

	username, displayName, err := fetch(ctx)
	if err != nil {
		if _, getErr := s.q.GetUser(ctx, id); getErr == nil {
			return nil
		}
		return fmt.Errorf("load profile: %w", err)
	}
	if username == "" {
		username = id.String()
	}
	if _, err := s.q.UpsertUser(ctx, sqlc.UpsertUserParams{ID: id, Username: username, DisplayName: displayName}); err != nil {
		return fmt.Errorf("save user: %w", err)
	}

	s.mu.Lock()
	s.synced[id] = time.Now()
	s.mu.Unlock()
	return nil
}

// Me returns the user's profile and stats.
func (s *Users) Me(ctx context.Context, id uuid.UUID) (Me, error) {
	user, err := s.q.GetUser(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Me{}, ErrNotFound
	}
	if err != nil {
		return Me{}, err
	}
	stats, err := s.q.GetUserStats(ctx, id)
	return Me{User: user, Stats: stats}, err
}
