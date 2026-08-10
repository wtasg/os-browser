package websocket

import (
	"log/slog"
	"sync"

	"github.com/wtasg/os-browser/src/server/models"
)

// Hub is a concurrency-safe registry of connected clients. Event sources
// (watchers, pollers) broadcast through it; it never knows or cares where an
// event came from, so new sources can be added without redesigning the bus.
type Hub struct {
	mu      sync.RWMutex
	clients map[*Client]struct{}
	logger  *slog.Logger
}

func NewHub(logger *slog.Logger) *Hub {
	if logger == nil {
		logger = slog.Default()
	}
	return &Hub{
		clients: make(map[*Client]struct{}),
		logger:  logger,
	}
}

func (h *Hub) register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
}

func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
}

// Broadcast delivers the event to every connected client. A client whose send
// buffer is full is a slow consumer and is disconnected rather than blocking
// the bus for everyone else.
func (h *Hub) Broadcast(ev models.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c.send <- ev:
		default:
			delete(h.clients, c)
			close(c.send)
			h.logger.Info("websocket client dropped (slow consumer)",
				"count", len(h.clients))
		}
	}
}

// ClientCount reports the number of registered connections.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
