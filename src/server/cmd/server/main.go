package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/wtasg/os-browser/src/server/api"
	"github.com/wtasg/os-browser/src/server/config"
	"github.com/wtasg/os-browser/src/server/database"
	"github.com/wtasg/os-browser/src/server/disk"
	"github.com/wtasg/os-browser/src/server/filesystem"
	"github.com/wtasg/os-browser/src/server/git"
	"github.com/wtasg/os-browser/src/server/models"
	"github.com/wtasg/os-browser/src/server/network"
	"github.com/wtasg/os-browser/src/server/websocket"
)

const (
	shutdownTimeout   = 10 * time.Second
	platformPollEvery = 30 * time.Second
	recentPruneEvery  = 1 * time.Hour
	recentPruneLimit  = 50
)

func main() {
	if err := run(); err != nil {
		slog.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

// run wires everything per plan.md §42: config → DB → filesystem → providers
// → event system → HTTP server, with graceful shutdown and non-zero exit on
// startup errors.
func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx := context.Background()

	// PostgreSQL connection with migrations; Connect retries with bounded
	// attempts and returns a clean error when unreachable (§42 steps 4–5).
	store, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer store.Close()
	logger.Info("database connected",
		"host", cfg.Database.Host, "port", cfg.Database.Port, "name", cfg.Database.Name)

	// Filesystem root is validated by config and again here (§42 step 3/6).
	fsys, err := filesystem.New(cfg.Filesystem.Root)
	if err != nil {
		return fmt.Errorf("filesystem: %w", err)
	}
	logger.Info("filesystem initialized", "root", fsys.Root())

	// Platform providers (§42 steps 7–9). Each degrades gracefully inside its
	// own provider when a subsystem is unavailable.
	disks := disk.New()
	netProv := network.New()
	gitProv := git.New()

	// WebSocket event bus + filesystem watcher (§42 step 10). The watcher
	// degrades gracefully: when the OS cannot create an inotify instance
	// (e.g. /proc/sys/fs/inotify/max_user_instances exhausted), the server
	// continues with poller-only change detection.
	hub := websocket.NewHub(logger)
	watcher, err := filesystem.NewWatcher(fsys.Root(), func(ev models.Event) {
		hub.Broadcast(ev)
	}, logger)
	if err != nil {
		logger.Warn("filesystem watcher unavailable, falling back to polling only", "error", err)
	} else {
		go watcher.Run()
		defer watcher.Close()
	}

	// Periodic platform-change poller; a subsystem error is logged and skipped.
	pollerCtx, stopPoller := context.WithCancel(context.Background())
	defer stopPoller()
	poller := websocket.NewPoller(hub, disks, netProv, platformPollEvery, logger)
	go poller.Run(pollerCtx)

	// Bound the recent-files table (§13 limit), starting immediately.
	defer startRecentPrune(logger, store, recentPruneEvery, recentPruneLimit)()

	// CORS origins are derived from the configured client (§28).
	server := api.NewServer(
		fsys,
		api.WithDatabase(store),
		api.WithDisks(disks),
		api.WithNetwork(netProv),
		api.WithGit(gitProv),
		api.WithHub(hub),
		api.WithAllowedOrigins(clientOrigins(cfg.Client)...),
		api.WithLogger(logger),
	)

	addr := cfg.Server.Address()
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.Serve(ln)
	}()
	logger.Info("server started", "addr", addr, "client", cfg.Client.Address())

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	logger.Info("server stopped")
	return nil
}

// clientOrigins builds the CORS allowlist from the configured client: the
// literal origin plus a localhost mirror when the host is loopback (users
// open localhost while Vite serves on 127.0.0.1).
func clientOrigins(c config.Client) []string {
	origins := []string{"http://" + c.Address()}
	if c.Host == "127.0.0.1" || c.Host == "::1" {
		origins = append(origins, "http://localhost:"+strconv.Itoa(c.Port))
	}
	return origins
}

// startRecentPrune periodically deletes recent-file entries beyond the limit,
// running immediately and then on a fixed schedule. The returned stop function
// cancels the loop and waits for it to exit. Failures are logged, never fatal.
func startRecentPrune(logger *slog.Logger, store database.Store, period time.Duration, limit int) func() {
	ctx, cancel := context.WithCancel(context.Background())
	prune := func() {
		pruneCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := store.PruneRecent(pruneCtx, limit); err != nil {
			logger.Warn("recent prune failed", "error", err)
		}
	}
	prune()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(period)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				prune()
			}
		}
	}()
	return func() {
		cancel()
		wg.Wait()
	}
}
