package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type recentAddRequest struct {
	Path     string `json:"path"`
	FileType string `json:"file_type"`
}

func (s *Server) handleRecentList(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			writeBadRequest(w, "", "limit must be a non-negative integer")
			return
		}
		limit = n
	}
	files, err := s.store.ListRecent(r.Context(), limit)
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, files)
}

// handleRecentAdd records a recently opened file. The path is validated
// through the filesystem layer before anything is written, so a client can
// never record a path outside the root (plan.md §13: do not trust the client).
func (s *Server) handleRecentAdd(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	var req recentAddRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBadRequest(w, "", "invalid JSON body")
		return
	}
	if req.Path == "" {
		writeBadRequest(w, "", "path is required")
		return
	}
	if _, err := s.fs.Stat(r.Context(), req.Path); err != nil {
		writeError(w, req.Path, err)
		return
	}
	if err := s.store.AddRecent(r.Context(), req.Path, req.FileType); err != nil {
		writeError(w, req.Path, err)
		return
	}
	files, err := s.store.ListRecent(r.Context(), 0)
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusCreated, files)
}
