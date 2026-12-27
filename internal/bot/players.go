package bot

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/CodeMarco05/monopoly-backend/database/sqlc"
)

// seats is how many bots of one personality can sit in the same game.
const seats = 8

// namespace makes bot IDs stable across restarts. No login has these IDs.
var namespace = uuid.MustParse("b0700000-0000-4000-8000-000000000000")

// Player is one computer player.
type Player struct {
	ID      uuid.UUID
	Profile Profile
}

func players() []Player {
	var all []Player
	for _, p := range Profiles {
		for i := range seats {
			all = append(all, Player{ID: uuid.NewSHA1(namespace, fmt.Appendf(nil, "%s-%d", p.Key, i)), Profile: p})
		}
	}
	return all
}

// register stores the bots as users, so that they can sit in games.
func register(ctx context.Context, db *sql.DB) (map[uuid.UUID]Profile, error) {
	q := sqlc.New(db)
	profiles := map[uuid.UUID]Profile{}
	for i, p := range players() {
		name := fmt.Sprintf("%s %d", p.Profile.Name, i%seats+1)
		if _, err := q.UpsertUser(ctx, sqlc.UpsertUserParams{ID: p.ID, Username: "bot", DisplayName: name}); err != nil {
			return nil, fmt.Errorf("save bot: %w", err)
		}
		profiles[p.ID] = p.Profile
	}
	return profiles, nil
}
