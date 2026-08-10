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
