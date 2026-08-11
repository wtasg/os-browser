package api

import (
	"encoding/json"
	"net/http"

	"github.com/wtasg/os-browser/src/server/filesystem"
)

// favoriteAddRequest is the JSON body of POST /api/favorites (plan.md §3).
// The client sends the application-path form ("~/..."), which is converted
// through AppToLogical before the filesystem is touched, so a favorite can
// never be stored outside the root. name and file_type are optional: when
// absent the server derives them from the validated stat.
type favoriteAddRequest struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	FileType string `json:"file_type"`
}

// favoriteRemoveRequest is the JSON body of DELETE /api/favorites (plan.md
// §3). Removal is always by database ID — never by path.
type favoriteRemoveRequest struct {
	ID int64 `json:"id"`
}

// handleFavoritesList returns every favorite, newest first.
func (s *Server) handleFavoritesList(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	favorites, err := s.store.ListFavorites(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, favorites)
}

// handleFavoriteAdd adds a favorite for the given application path (plan.md
// §3). The path is validated and stat'd through the filesystem layer, and is
// stored in the canonical "~/..." application form. Re-favoriting an existing
// path is idempotent. The returned body is the single added favorite (201).
func (s *Server) handleFavoriteAdd(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	var req favoriteAddRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBadRequest(w, "", "invalid JSON body")
		return
	}
	if req.Path == "" {
		writeBadRequest(w, "", "path is required")
		return
	}

	fs, ok := s.fs.(*filesystem.LinuxFilesystem)
	if !ok {
		writeError(w, req.Path, filesystem.ErrUnsupportedOperation)
		return
	}
	app, err := fs.AppToLogical(req.Path)
	if err != nil {
		writeError(w, req.Path, err)
		return
	}
	info, err := s.fs.Stat(r.Context(), app)
	if err != nil {
		writeError(w, req.Path, err)
		return
	}

	name := req.Name
	if name == "" {
		name = info.Name
	}
	fileType := req.FileType
	if fileType == "" {
		fileType = string(info.Type)
	}

	fav, err := s.store.AddFavorite(r.Context(), fs.LogicalToApp(app), name, fileType)
	if err != nil {
		writeError(w, req.Path, err)
		return
	}
	writeJSON(w, http.StatusCreated, fav)
}

// handleFavoriteRemove removes a favorite by its database ID (plan.md §3:
// delete by ID, never by path) and returns the updated favorites list.
func (s *Server) handleFavoriteRemove(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	var req favoriteRemoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBadRequest(w, "", "invalid JSON body")
		return
	}
	if req.ID <= 0 {
		writeBadRequest(w, "", "id is required")
		return
	}
	if err := s.store.RemoveFavorite(r.Context(), req.ID); err != nil {
		writeError(w, "", err)
		return
	}
	favorites, err := s.store.ListFavorites(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, favorites)
}
