package websocket

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/wtasg/os-browser/src/server/models"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
	sendBufferSize = 16
)

// Client is a single WebSocket connection owned by a hub. It buffers outgoing
// events so a slow client never blocks the broadcast path.
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan models.Event

	closeOnce sync.Once
	done      chan struct{}
}

func (c *Client) close() {
	c.closeOnce.Do(func() { close(c.done) })
}

// ServeWS upgrades the request to a WebSocket, registers the client with the
// hub, and runs the read/write pumps. It blocks until the connection closes.
// Origins outside the allowlist are rejected with a 403 so the WebSocket
// enforces the same boundary as the REST CORS policy.
func ServeWS(hub *Hub, logger *slog.Logger, allowOrigins []string, w http.ResponseWriter, r *http.Request) {
	if hub == nil {
		http.Error(w, "websocket not enabled", http.StatusServiceUnavailable)
		return
	}
	if logger == nil {
		logger = slog.Default()
	}
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     originAllowlist(allowOrigins),
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Debug("websocket upgrade failed", "error", err)
		return
	}

	c := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan models.Event, sendBufferSize),
		done: make(chan struct{}),
	}
	hub.register(c)
	logger.Info("websocket connected", "count", hub.ClientCount())

	go c.writePump()
	c.readPump()

	logger.Info("websocket disconnected", "count", hub.ClientCount())
}

func originAllowlist(allowOrigins []string) func(*http.Request) bool {
	allowed := make(map[string]bool, len(allowOrigins))
	for _, o := range allowOrigins {
		allowed[o] = true
	}
	return func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		return origin == "" || allowed[origin]
	}
}

// readPump consumes inbound frames (pings, pongs, close) and keeps the
// connection alive by extending the read deadline on every pong. It blocks
// until the peer disconnects or the connection fails, then tears everything
// down.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister(c)
		c.close()
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

// writePump drains the send buffer, sends a ping on a fixed schedule, and
// exits when the client is closed or a write fails.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case ev, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			if err := c.conn.WriteJSON(ev); err != nil {
				return
			}
		case <-c.done:
			return
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
