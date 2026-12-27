// Package live tells open connections that a game has changed. It lives
// in memory, so it works for a single server process.
package live

import (
	"sync"

	"github.com/google/uuid"
)

// Hub distributes change signals per game.
type Hub struct {
	mu   sync.Mutex
	subs map[uuid.UUID]map[chan struct{}]struct{}
	done chan struct{}
	once sync.Once
}

// NewHub returns an empty hub.
func NewHub() *Hub {
	return &Hub{subs: map[uuid.UUID]map[chan struct{}]struct{}{}, done: make(chan struct{})}
}

// Subscribe returns a channel that receives a signal after the game
// changed. Signals are merged while the reader is busy, so the reader has
// to load what is new. Call cancel when done.
func (h *Hub) Subscribe(gameID uuid.UUID) (changed <-chan struct{}, cancel func()) {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[gameID] == nil {
		h.subs[gameID] = map[chan struct{}]struct{}{}
	}
	h.subs[gameID][ch] = struct{}{}

	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.subs[gameID], ch)
		if len(h.subs[gameID]) == 0 {
			delete(h.subs, gameID)
		}
	}
}

// Publish signals all subscribers of a game. It never blocks.
func (h *Hub) Publish(gameID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[gameID] {
		select {
		case ch <- struct{}{}:
		default: // a signal is already waiting
		}
	}
}

// Done is closed when the server shuts down.
func (h *Hub) Done() <-chan struct{} { return h.done }

// Close ends all connections.
func (h *Hub) Close() { h.once.Do(func() { close(h.done) }) }
