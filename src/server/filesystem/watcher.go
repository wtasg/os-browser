package filesystem

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/wtasg/os-browser/src/server/models"
)

// Watcher emits filesystem.changed events for changes inside the filesystem
// root using fsnotify. It watches the root and every directory beneath it,
// adding new directories as they appear, and maps each event to the logical
// (root-relative) path used by the REST API. The initial implementation does
// not promise real-time coverage of every edge case (plan.md §22).
type Watcher struct {
	root   string
	fsnot  *fsnotify.Watcher
	emit   func(models.Event)
	logger *slog.Logger
}

// NewWatcher creates a watcher for root and seeds it with every directory
// currently under root. emit receives each change event. It returns an error
// if the inotify watcher cannot be created.
func NewWatcher(root string, emit func(models.Event), logger *slog.Logger) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if logger == nil {
		logger = slog.Default()
	}
	w := &Watcher{root: root, fsnot: fw, emit: emit, logger: logger}
	if err := w.seed(); err != nil {
		fw.Close()
		return nil, err
	}
	return w, nil
}

// seed registers root and all of its subdirectories with the OS watcher.
func (w *Watcher) seed() error {
	return filepath.WalkDir(w.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if err := w.fsnot.Add(path); err != nil {
			return err
		}
		return nil
	})
}

// Run blocks, forwarding watcher events until Close closes the underlying
// watcher. It should run on its own goroutine.
func (w *Watcher) Run() {
	for {
		select {
		case ev, ok := <-w.fsnot.Events:
			if !ok {
				return
			}
			w.handle(ev)
		case err, ok := <-w.fsnot.Errors:
			if !ok {
				return
			}
			w.logger.Warn("filesystem watcher error", "error", err)
		}
	}
}

func (w *Watcher) handle(ev fsnotify.Event) {
	if ev.Op&fsnotify.Create != 0 {
		if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
			_ = w.fsnot.Add(ev.Name)
		}
	}
	// Defensive guard: only events inside the root are reported.
	if !withinRoot(w.root, ev.Name) {
		return
	}
	if w.emit != nil {
		w.emit(models.Event{
			Type: models.EventFilesystemChanged,
			Path: logicalPath(w.root, ev.Name),
		})
	}
}

// logicalPath converts an absolute physical path inside root to the
// leading-slash logical form used by the API (e.g. "/project/src").
func logicalPath(root, abs string) string {
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == "." {
		return "/"
	}
	return "/" + filepath.ToSlash(rel)
}

// Close stops the watcher and releases its resources. Run returns promptly.
func (w *Watcher) Close() error {
	return w.fsnot.Close()
}
