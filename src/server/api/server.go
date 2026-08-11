package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/wtasg/os-browser/src/server/database"
	"github.com/wtasg/os-browser/src/server/disk"
	"github.com/wtasg/os-browser/src/server/filesystem"
	"github.com/wtasg/os-browser/src/server/git"
	"github.com/wtasg/os-browser/src/server/network"
	"github.com/wtasg/os-browser/src/server/websocket"
)

const defaultReadLimit = 1 << 20

type Server struct {
	fs           filesystem.Filesystem
	store        database.Store
	disks        disk.Provider
	network      network.Provider
	git          git.Provider
	hub          *websocket.Hub
	logger       *slog.Logger
	readLimit    int64
	allowOrigins []string
}

type Option func(*Server)

func WithDatabase(store database.Store) Option {
	return func(s *Server) { s.store = store }
}

func WithDisks(p disk.Provider) Option {
	return func(s *Server) { s.disks = p }
}

func WithNetwork(p network.Provider) Option {
	return func(s *Server) { s.network = p }
}

func WithGit(p git.Provider) Option {
	return func(s *Server) { s.git = p }
}

func WithHub(h *websocket.Hub) Option {
	return func(s *Server) { s.hub = h }
}

func WithReadLimit(n int64) Option {
	return func(s *Server) { s.readLimit = n }
}

func WithAllowedOrigins(origins ...string) Option {
	return func(s *Server) { s.allowOrigins = origins }
}

func WithLogger(l *slog.Logger) Option {
	return func(s *Server) { s.logger = l }
}

func NewServer(fs filesystem.Filesystem, opts ...Option) *Server {
	s := &Server{
		fs:        fs,
		logger:    slog.Default(),
		readLimit: defaultReadLimit,
	}
	for _, o := range opts {
		o(s)
	}
	if s.allowOrigins == nil {
		s.allowOrigins = []string{"http://localhost:25002", "http://127.0.0.1:25002"}
	}
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/filesystem/root", s.handleRoot)
	mux.HandleFunc("POST /api/filesystem/list", s.handleList)
	mux.HandleFunc("GET /api/filesystem/stat", s.handleStat)
	mux.HandleFunc("GET /api/filesystem/read", s.handleRead)
	mux.HandleFunc("GET /api/filesystem/raw", s.handleRaw)
	mux.HandleFunc("POST /api/filesystem/search", s.handleSearch)
	mux.HandleFunc("POST /api/filesystem/text-search", s.handleTextSearch)
	mux.HandleFunc("GET /api/favorites", s.handleFavoritesList)
	mux.HandleFunc("POST /api/favorites", s.handleFavoriteAdd)
	mux.HandleFunc("DELETE /api/favorites", s.handleFavoriteRemove)
	mux.HandleFunc("GET /api/favorites/names", s.handleListFavoriteFilenames)
	mux.HandleFunc("GET /api/disks", s.handleDisks)
	mux.HandleFunc("GET /api/network/interfaces", s.handleNetworkInterfaces)
	mux.HandleFunc("GET /api/network/connections", s.handleNetworkConnections)
	mux.HandleFunc("GET /api/network/bluetooth", s.handleNetworkBluetooth)
	mux.HandleFunc("GET /api/network/usb", s.handleNetworkUSB)
	mux.HandleFunc("GET /api/git/info", s.handleGitInfo)
	mux.HandleFunc("GET /api/recent", s.handleRecentList)
	mux.HandleFunc("POST /api/recent", s.handleRecentAdd)
	mux.HandleFunc("GET /api/settings", s.handleSettingsGet)
	mux.HandleFunc("PUT /api/settings", s.handleSettingsPut)
	mux.HandleFunc("GET /ws", s.handleWS)
	// Catch-all: unmatched paths return the same structured JSON error shape
	// as every handler, never the mux's plain-text 404.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: ErrorBody{Code: codeNotFound, Message: "Not found"},
		})
	})
	return withCORS(s.allowOrigins, mux)
}

func withCORS(allowOrigins []string, next http.Handler) http.Handler {
	allowed := make(map[string]bool, len(allowOrigins))
	for _, o := range allowOrigins {
		allowed[o] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	resp := map[string]string{"status": "ok"}
	if s.store != nil {
		if err := s.store.Ping(ctx); err != nil {
			resp["database"] = "error"
		} else {
			resp["database"] = "ok"
		}
	}
	if _, err := s.fs.Stat(ctx, ""); err != nil {
		resp["filesystem"] = "error"
	} else {
		resp["filesystem"] = "ok"
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	websocket.ServeWS(s.hub, s.logger, s.allowOrigins, w, r)
}
