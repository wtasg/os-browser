package websocket

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/wtasg/os-browser/src/server/models"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newHubServer(t *testing.T, hub *Hub, allowOrigins []string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ServeWS(hub, discardLogger(), allowOrigins, w, r)
	})
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func wsURL(ts *httptest.Server) string {
	return "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
}

func dial(t *testing.T, url string, h http.Header) *websocket.Conn {
	t.Helper()
	conn, resp, err := websocket.DefaultDialer.Dial(url, h)
	if err != nil {
		t.Fatalf("dial %s: %v (resp=%v)", url, err, resp)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func readEvent(t *testing.T, conn *websocket.Conn) models.Event {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read message: %v", err)
	}
	var ev models.Event
	if err := json.Unmarshal(data, &ev); err != nil {
		t.Fatalf("decode event %s: %v", data, err)
	}
	return ev
}

func waitFor(t *testing.T, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(msg)
}

func TestHubBroadcastsToAllClients(t *testing.T) {
	hub := NewHub(nil)
	ts := newHubServer(t, hub, nil)

	conn1 := dial(t, wsURL(ts), nil)
	conn2 := dial(t, wsURL(ts), nil)
	waitFor(t, func() bool { return hub.ClientCount() == 2 }, "two clients should register")

	hub.Broadcast(models.Event{Type: models.EventFilesystemChanged, Path: "/project"})

	for i, conn := range []*websocket.Conn{conn1, conn2} {
		ev := readEvent(t, conn)
		if ev.Type != models.EventFilesystemChanged || ev.Path != "/project" {
			t.Errorf("client %d event = %+v", i, ev)
		}
	}
}

func TestHubUnregisterOnDisconnect(t *testing.T) {
	hub := NewHub(nil)
	ts := newHubServer(t, hub, nil)

	conn := dial(t, wsURL(ts), nil)
	waitFor(t, func() bool { return hub.ClientCount() == 1 }, "client should register")

	conn.Close()
	waitFor(t, func() bool { return hub.ClientCount() == 0 }, "client should unregister after close")
}

func TestHubSurvivesDisconnectedClientBroadcast(t *testing.T) {
	hub := NewHub(nil)
	ts := newHubServer(t, hub, nil)

	conn := dial(t, wsURL(ts), nil)
	waitFor(t, func() bool { return hub.ClientCount() == 1 }, "client should register")

	conn.Close()
	waitFor(t, func() bool { return hub.ClientCount() == 0 }, "client should unregister after close")

	hub.Broadcast(models.Event{Type: models.EventDiskChanged})
}

func TestServeWSRejectsDisallowedOrigin(t *testing.T) {
	hub := NewHub(nil)
	ts := newHubServer(t, hub, []string{"http://localhost:25002"})

	h := http.Header{}
	h.Set("Origin", "http://evil.example")
	_, resp, err := websocket.DefaultDialer.Dial(wsURL(ts), h)
	if err == nil {
		t.Fatal("expected origin rejection")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Errorf("status = %v, want 403", resp)
	}
}

func TestServeWSAllowsConfiguredOrigin(t *testing.T) {
	hub := NewHub(nil)
	ts := newHubServer(t, hub, []string{"http://localhost:25002"})

	h := http.Header{}
	h.Set("Origin", "http://localhost:25002")
	conn := dial(t, wsURL(ts), h)
	waitFor(t, func() bool { return hub.ClientCount() == 1 }, "client should register")
	_ = conn
}
