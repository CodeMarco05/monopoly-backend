package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// GameStatus is the phase a game is in.
type GameStatus string

// The phases of a game, in order.
const (
	StatusWaiting  GameStatus = "waiting"
	StatusRunning  GameStatus = "running"
	StatusFinished GameStatus = "finished"
)

// Game is a game as it may be shown to clients. It never carries the
// password hash.
type Game struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	OwnerID    uuid.UUID  `json:"owner_id"`
	Private    bool       `json:"private"`
	MaxPlayers int        `json:"max_players"` // 0 means no limit
	Status     GameStatus `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	MapID      *uuid.UUID `json:"map_id"` // nil if the map was deleted
	WinnerID   *uuid.UUID `json:"winner_id"`
}

// Player is a participant of a game.
type Player struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Seat        int64     `json:"seat"`
}

// GameDetail is a game with its players.
type GameDetail struct {
	Game
	Players []Player `json:"players"`
	// JoinCode is only set for players of the game.
	JoinCode string `json:"join_code,omitempty"`
}

// State is one saved snapshot of a game.
type State struct {
	Version   int64           `json:"version"`
	ActorID   uuid.UUID       `json:"actor_id"`
	Action    string          `json:"action"`
	Data      json.RawMessage `json:"state"`
	CreatedAt time.Time       `json:"created_at"`
}
