package api

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/wtasg/os-browser/src/server/disk"
)

// diskEntry decorates a provider disk with whether its mount point is
// reachable inside the filesystem root (plan.md §19). Navigation is only
// enabled for mounts the user can legitimately browse, never outside the
// home-directory boundary.
type diskEntry struct {
	disk.Disk
	InRoot bool `json:"in_root"`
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
		entries = append(entries, diskEntry{Disk: d, InRoot: s.diskNavigable(r.Context(), d.MountPoint)})
	}
	writeJSON(w, http.StatusOK, entries)
}

// diskNavigable reports whether the mount point maps to a directory inside
// the filesystem root. The check runs through the validated filesystem layer
// (Stat on the derived logical path) so symlink escape attempts and paths
// outside the root are never reported as navigable.
func (s *Server) diskNavigable(ctx context.Context, mount string) bool {
	if mount == "" {
		return false
	}
	var logical string
	if mount == s.fs.Root() {
		logical = ""
	} else {
		rel, err := filepath.Rel(s.fs.Root(), mount)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return false
		}
		logical = filepath.ToSlash(rel)
	}
	_, err := s.fs.Stat(ctx, logical)
	return err == nil
}
