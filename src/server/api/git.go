package api

import (
	"net/http"
)

// handleGitInfo reports git status for a logical filesystem path. The path is
// validated by the filesystem layer first — traversal is rejected and
// symlinks are confined to the root — and the git provider receives the
// resolved absolute path. When git itself is unavailable the provider returns
// nil info and browsing is never blocked (plan.md §34).
func (s *Server) handleGitInfo(w http.ResponseWriter, r *http.Request) {
	if s.git == nil {
		writeJSON(w, http.StatusOK, nil)
		return
	}
	p := r.URL.Query().Get("path")
	info, err := s.fs.Stat(r.Context(), p)
	if err != nil {
		writeError(w, p, err)
		return
	}
	gitInfo, err := s.git.RepositoryInfo(r.Context(), info.AbsolutePath)
	if err != nil {
		writeError(w, p, err)
		return
	}
	writeJSON(w, http.StatusOK, gitInfo)
}
