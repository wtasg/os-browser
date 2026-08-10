package api

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/wtasg/os-browser/src/server/disk"
)

// diskEntry decorates a provider disk with a navigable root-relative path
// (plan.md §19). Path is the canonical client form ("/" for the root itself,
// "/data" for a mount under it) when the mount is reachable inside the
// filesystem root, and "" otherwise. Navigation is only enabled for mounts the
// user can legitimately browse, never outside the home-directory boundary.
type diskEntry struct {
	disk.Disk
	Path string `json:"path"`
}

func (s *Server) handleDisks(w http.ResponseWriter, r *http.Request) {
	if s.disks == nil {
		writeJSON(w, http.StatusOK, []diskEntry{})
		return
	}
	disks, err := s.disks.ListDisks(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	entries := make([]diskEntry, 0, len(disks))
	for _, d := range disks {
		entries = append(entries, diskEntry{Disk: d, Path: s.diskPath(r.Context(), d.MountPoint)})
	}
	writeJSON(w, http.StatusOK, entries)
}

// diskPath returns the canonical root-relative path for a mount that maps to a
// directory inside the filesystem root, or "" when it does not. The check runs
// through the validated filesystem layer (Stat on the derived logical path) so
// symlink escape attempts and paths outside the root are never navigable.
func (s *Server) diskPath(ctx context.Context, mount string) string {
	if mount == "" {
		return ""
	}
	var logical string
	if mount == s.fs.Root() {
		logical = ""
	} else {
		rel, err := filepath.Rel(s.fs.Root(), mount)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return ""
		}
		logical = filepath.ToSlash(rel)
	}
	if _, err := s.fs.Stat(ctx, logical); err != nil {
		return ""
	}
	if logical == "" {
		return "/"
	}
	return "/" + logical
}
