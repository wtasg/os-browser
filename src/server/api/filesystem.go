package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/wtasg/os-browser/src/server/models"
)

type readResponse struct {
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	Truncated bool   `json:"truncated"`
	Content   string `json:"content"`
}

type searchResponse struct {
	Results []models.SearchResult `json:"results"`
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"root":          "/",
		"absolute_root": s.fs.Root(),
	})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")

	opts := models.ListOptions{}
	if raw := r.URL.Query().Get("page_size"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			writeBadRequest(w, p, "page_size must be a non-negative integer")
			return
		}
		opts.PageSize = n
	}
	if c := r.URL.Query().Get("cursor"); c != "" {
		opts.Cursor = c
	}

	listing, err := s.fs.List(r.Context(), p, opts)
	if err != nil {
		writeError(w, p, err)
		return
	}
	writeJSON(w, http.StatusOK, listing)
}

func (s *Server) handleStat(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	info, err := s.fs.Stat(r.Context(), p)
	if err != nil {
		writeError(w, p, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleRead(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")

	info, err := s.fs.Stat(r.Context(), p)
	if err != nil {
		writeError(w, p, err)
		return
	}

	rc, err := s.fs.Read(r.Context(), p)
	if err != nil {
		writeError(w, p, err)
		return
	}
	defer rc.Close()

	limit := int(s.readLimit)
	content, truncated := readLimited(rc, limit)

	writeJSON(w, http.StatusOK, readResponse{
		Path:      p,
		Size:      info.Size,
		Truncated: truncated,
		Content:   content,
	})
}

func readLimited(rc io.Reader, limit int) (string, bool) {
	buf := make([]byte, limit+1)
	n, err := io.ReadFull(rc, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", false
	}
	if n > limit {
		return string(buf[:limit]), true
	}
	return string(buf[:n]), false
}

func (s *Server) parseSearch(r *http.Request, text bool) (models.SearchOptions, bool) {
	opts := models.SearchOptions{
		Query:      strings.TrimSpace(r.URL.Query().Get("query")),
		Root:       r.URL.Query().Get("root"),
		TextSearch: text,
	}
	if raw := r.URL.Query().Get("max_results"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return opts, false
		}
		opts.MaxResults = n
	}
	if raw := r.URL.Query().Get("max_file_bytes"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return opts, false
		}
		opts.MaxFileBytes = n
	}
	return opts, true
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	opts, ok := s.parseSearch(r, false)
	if !ok {
		writeBadRequest(w, opts.Root, "invalid search parameter")
		return
	}
	if opts.Query == "" {
		writeBadRequest(w, opts.Root, "query is required")
		return
	}
	results, err := s.fs.Search(r.Context(), opts)
	if err != nil {
		writeError(w, opts.Root, err)
		return
	}
	writeJSON(w, http.StatusOK, searchResponse{Results: results})
}

func (s *Server) handleTextSearch(w http.ResponseWriter, r *http.Request) {
	opts, ok := s.parseSearch(r, true)
	if !ok {
		writeBadRequest(w, opts.Root, "invalid search parameter")
		return
	}
	if opts.Query == "" {
		writeBadRequest(w, opts.Root, "query is required")
		return
	}
	results, err := s.fs.Search(r.Context(), opts)
	if err != nil {
		writeError(w, opts.Root, err)
		return
	}
	writeJSON(w, http.StatusOK, searchResponse{Results: results})
}
