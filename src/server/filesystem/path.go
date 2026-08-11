package filesystem

import (
	"errors"
	"path/filepath"
	"strings"
)

var (
	ErrInvalidPath    = errors.New("invalid path")
	ErrOutsideRoot    = errors.New("path escapes filesystem root")
	ErrNotDirectory   = errors.New("not a directory")
	ErrNotFile        = errors.New("not a regular file")
	ErrNotImplemented = errors.New("not implemented")
	// ErrUnsupportedOperation reports that the operation requires a Linux
	// filesystem backend (application-path conversion for favorites).
	ErrUnsupportedOperation = errors.New("unsupported operation")
)

func validateLogical(rel string) error {
	for _, part := range strings.Split(rel, "/") {
		switch part {
		case "", ".", "..":
			return ErrInvalidPath
		}
	}
	return nil
}

func (fs *LinuxFilesystem) resolve(logical string) (string, error) {
	trimmed := strings.TrimSuffix(logical, "/")
	if trimmed == "" {
		return fs.root, nil
	}
	if strings.HasPrefix(trimmed, "/") {
		return "", ErrInvalidPath
	}
	if err := validateLogical(trimmed); err != nil {
		return "", err
	}

	candidate := filepath.Clean(filepath.Join(fs.root, filepath.FromSlash(trimmed)))
	if !withinRoot(fs.root, candidate) {
		return "", ErrInvalidPath
	}

	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", err
	}
	if !withinRoot(fs.root, resolved) {
		return "", ErrOutsideRoot
	}
	return resolved, nil
}

// withinRoot reports whether p is inside the root directory.
func withinRoot(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// AppToLogical converts an application path (plan.md §3, §14) to the
// root-relative logical form the resolver accepts (no leading slash,
// "" = root):
//
//	"~/projects/os-browser" -> "projects/os-browser"
//	"~" or "~/"             -> ""
//	"/home/user/foo"        -> "foo"      (only when inside the root)
//	"foo"                   -> "foo"      (already logical form)
//
// An absolute path outside the root is rejected, so favorites can never escape
// the filesystem boundary. Symlinks are not resolved or followed here: the
// superficial path is converted and validated as-is (plan.md §3).
func (fs *LinuxFilesystem) AppToLogical(app string) (string, error) {
	app = strings.TrimSpace(app)
	if app == "" {
		return "", ErrInvalidPath
	}
	switch {
	case app == "~" || app == "~/":
		return "", nil
	case strings.HasPrefix(app, "~/"):
		return strings.TrimPrefix(app, "~/"), nil
	case filepath.IsAbs(app):
		abs := filepath.Clean(app)
		rel, err := filepath.Rel(fs.root, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", ErrOutsideRoot
		}
		return filepath.ToSlash(rel), nil
	default:
		return app, nil
	}
}

// LogicalToApp converts a root-relative logical path to the canonical
// application representation stored in the database and sent on the wire:
// the root becomes "~", everything else becomes "~/..." (plan.md §3, §14).
func (fs *LinuxFilesystem) LogicalToApp(logical string) string {
	logical = strings.TrimSpace(logical)
	if logical == "" || logical == "/" {
		return "~"
	}
	return "~/" + strings.TrimPrefix(logical, "/")
}
