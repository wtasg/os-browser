package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/wtasg/os-browser/src/server/filesystem"
)

const defaultReadLimit = 1 << 20

// databasePinger is the minimal store capability the health check needs,
// so the API layer depends on an interface rather than the database package.
type databasePinger interface {
	Ping(ctx context.Context) error
}

type Server struct {
	fs           filesystem.Filesystem
	store        databasePinger
	logger       *slog.Logger
	readLimit    int64
	allowOrigins []string
}

type Option func(*Server)

func WithDatabase(store databasePinger) Option {
	return func(s *Server) { s.store = store }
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
	mux.HandleFunc("GET /api/filesystem/list", s.handleList)
	mux.HandleFunc("GET /api/filesystem/stat", s.handleStat)
	mux.HandleFunc("GET /api/filesystem/read", s.handleRead)
	mux.HandleFunc("GET /api/filesystem/search", s.handleSearch)
	mux.HandleFunc("GET /api/filesystem/text-search", s.handleTextSearch)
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
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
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
	writeJSON(w, http.StatusOK, resp)
}
