package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	gws "github.com/gorilla/websocket"
	"github.com/wtasg/os-browser/src/server/models"
	"github.com/wtasg/os-browser/src/server/websocket"
)

func testHub(t *testing.T) *websocket.Hub {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return websocket.NewHub(logger)
}

func wsURLFromHTTP(url string) string {
	return "ws" + strings.TrimPrefix(url, "http") + "/ws"
}

func TestWSRouteBroadcasts(t *testing.T) {
	hub := testHub(t)
	ts := newTestServer(t, t.TempDir(), WithHub(hub))

	conn, _, err := gws.DefaultDialer.Dial(wsURLFromHTTP(ts.URL), nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if hub.ClientCount() == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	hub.Broadcast(models.Event{Type: models.EventDiskChanged})

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var ev models.Event
	if err := json.Unmarshal(data, &ev); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	if ev.Type != models.EventDiskChanged {
		t.Errorf("event = %+v", ev)
	}
}

func TestWSRouteWithoutHubRejected(t *testing.T) {
	ts := newTestServer(t, t.TempDir())
	_, resp, err := gws.DefaultDialer.Dial(wsURLFromHTTP(ts.URL), nil)
	if err == nil {
		t.Fatal("expected dial to fail without a hub")
	}
	if resp == nil || resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %v, want 503", resp)
	}
}
