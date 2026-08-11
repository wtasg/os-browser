package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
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

// listRequest is the JSON body of POST /api/filesystem/list (plan.md §14):
// path-bearing filesystem requests use request bodies, never query parameters.
type listRequest struct {
	Path     string `json:"path"`
	PageSize int    `json:"page_size"`
	Cursor   string `json:"cursor"`
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"root":          "/",
		"absolute_root": s.fs.Root(),
	})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	var req listRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBadRequest(w, "", "invalid JSON body")
		return
	}

	opts := models.ListOptions{}
	if req.PageSize < 0 {
		writeBadRequest(w, req.Path, "page_size must be a non-negative integer")
		return
	}
	if req.PageSize > 0 {
		opts.PageSize = req.PageSize
	}
	if req.Cursor != "" {
		opts.Cursor = req.Cursor
	}

	listing, err := s.fs.List(r.Context(), req.Path, opts)
	if err != nil {
		writeError(w, req.Path, err)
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

// previewContentTypes maps the supported preview extensions (plan.md §14) to
// the Content-Type served by the raw endpoint. Unknown types fall back to a
// generic binary type so the browser treats them as opaque bytes.
var previewContentTypes = map[string]string{
	"txt":      "text/plain; charset=utf-8",
	"md":       "text/markdown; charset=utf-8",
	"markdown": "text/markdown; charset=utf-8",
	"pdf":      "application/pdf",
	"png":      "image/png",
	"jpg":      "image/jpeg",
	"jpeg":     "image/jpeg",
	"gif":      "image/gif",
	"webp":     "image/webp",
	"bmp":      "image/bmp",
	"avif":     "image/avif",
	"svg":      "image/svg+xml",
}

// svgCSP is applied to SVG responses so that arbitrary active content inside
// a document cannot compromise the app: no scripts, no external resources,
// only inline styles and data: images (plan.md §14 "SVG should be treated
// carefully").
const svgCSP = "default-src 'none'; script-src 'none'; style-src 'unsafe-inline'; " +
	"img-src data:; media-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'"

func previewContentType(logical string) string {
	ext := strings.ToLower(filepath.Ext(logical))
	if ct, ok := previewContentTypes[strings.TrimPrefix(ext, ".")]; ok {
		return ct
	}
	return "application/octet-stream"
}

// handleRaw streams a file's raw bytes for native viewers (PDF iframe, image
// tags, SVG documents). Unlike /api/filesystem/read it is not bounded by
// readLimit: PDFs and images are streamed to the browser, which renders them
// natively. It shares the same read-only, boundary-checked Read() path.
func (s *Server) handleRaw(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")

	rc, err := s.fs.Read(r.Context(), p)
	if err != nil {
		writeError(w, p, err)
		return
	}
	defer rc.Close()

	ct := previewContentType(p)
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if ct == "image/svg+xml" {
		w.Header().Set("Content-Security-Policy", svgCSP)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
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

type searchRequest struct {
	Query       string `json:"query"`
	Root        string `json:"root"`
	MaxResults  int    `json:"max_results"`
	MaxFileSize int    `json:"max_file_bytes"`
}

func (s *Server) parseSearch(r *http.Request, text bool) (models.SearchOptions, bool) {
	var req searchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return models.SearchOptions{}, false
	}
	opts := models.SearchOptions{
		Query:      strings.TrimSpace(req.Query),
		Root:       req.Root,
		TextSearch: text,
	}
	if req.MaxResults != 0 {
		if req.MaxResults < 0 {
			return opts, false
		}
		opts.MaxResults = req.MaxResults
	}
	if req.MaxFileSize != 0 {
		if req.MaxFileSize < 0 {
			return opts, false
		}
		opts.MaxFileBytes = req.MaxFileSize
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

// handleListFavoriteFilenames lists only the base names of favorited files
// (client displays them in a toolbar dropdown; plan.md §15).
func (s *Server) handleListFavoriteFilenames(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	favorites, err := s.store.ListFavorites(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	names := make([]string, 0, len(favorites))
	for _, f := range favorites {
		names = append(names, f.Name)
	}
	writeJSON(w, http.StatusOK, struct {
		Names []string `json:"names"`
	}{Names: names})
}
