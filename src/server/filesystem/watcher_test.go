package filesystem

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wtasg/os-browser/src/server/models"
)

func newTestWatcher(t *testing.T, root string, events chan models.Event) *Watcher {
	t.Helper()
	w, err := NewWatcher(root, func(ev models.Event) { events <- ev }, nil)
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	go w.Run()
	t.Cleanup(func() { _ = w.Close() })
	return w
}

func nextEvent(t *testing.T, events chan models.Event) models.Event {
	t.Helper()
	select {
	case ev := <-events:
		return ev
	case <-time.After(3 * time.Second):
		t.Fatal("no event within 3s")
		return models.Event{}
	}
}

// drainFor consumes queued events for a short quiet window. A single filesystem
// operation can produce several fsnotify events (create, write, chmod), so
// tests drain before asserting that no further events arrive.
func drainFor(events chan models.Event, d time.Duration) {
	deadline := time.After(d)
	for {
		select {
		case <-events:
		case <-deadline:
			return
		}
	}
}

func TestWatcherEmitsTopLevelChange(t *testing.T) {
	root := t.TempDir()
	events := make(chan models.Event, 16)
	newTestWatcher(t, root, events)

	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	ev := nextEvent(t, events)
	if ev.Type != models.EventFilesystemChanged || ev.Path != "/a.txt" {
		t.Errorf("event = %+v, want filesystem.changed /a.txt", ev)
	}
}

func TestWatcherWatchesNewSubdirectory(t *testing.T) {
	root := t.TempDir()
	events := make(chan models.Event, 32)
	newTestWatcher(t, root, events)

	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	sawSub := false
	for !sawSub {
		ev := nextEvent(t, events)
		if ev.Path == "/sub" {
			sawSub = true
		}
	}

	if err := os.WriteFile(filepath.Join(sub, "b.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	sawNested := false
	for !sawNested {
		ev := nextEvent(t, events)
		if ev.Type == models.EventFilesystemChanged && ev.Path == "/sub/b.txt" {
			sawNested = true
		}
	}
}

func TestWatcherCloseStopsEvents(t *testing.T) {
	root := t.TempDir()
	events := make(chan models.Event, 16)
	w, err := NewWatcher(root, func(ev models.Event) { events <- ev }, nil)
	if err != nil {
		t.Fatal(err)
	}
	go w.Run()

	if err := os.WriteFile(filepath.Join(root, "before.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if ev := nextEvent(t, events); ev.Path != "/before.txt" {
		t.Errorf("event = %+v", ev)
	}
	drainFor(events, 150*time.Millisecond)

	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if err := os.WriteFile(filepath.Join(root, "after.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-events:
		t.Errorf("event after close: %+v", ev)
	case <-time.After(300 * time.Millisecond):
	}
}
