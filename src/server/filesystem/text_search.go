package filesystem

import (
	"bytes"
	"context"
	"errors"
	"io"
	iofs "io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/wtasg/os-browser/src/server/models"
)

var textSearchExtensions = map[string]struct{}{
	".txt": {}, ".md": {}, ".markdown": {},
	".go": {}, ".rs": {}, ".py": {}, ".js": {}, ".ts": {}, ".jsx": {}, ".tsx": {},
	".c": {}, ".h": {}, ".cpp": {}, ".hpp": {}, ".java": {}, ".sh": {}, ".bash": {},
	".html": {}, ".htm": {}, ".css": {}, ".xml": {}, ".yaml": {}, ".yml": {},
	".json": {}, ".toml": {}, ".ini": {}, ".conf": {}, ".cfg": {}, ".log": {},
	".csv": {}, ".sql": {},
}

const maxSearchLineBytes = 64 << 10

func (fs *LinuxFilesystem) textSearch(ctx context.Context, options models.SearchOptions) ([]models.SearchResult, error) {
	startAbs, rootLogical, err := fs.searchStart(ctx, options)
	if err != nil {
		return nil, err
	}

	maxResults := options.MaxResults
	if maxResults <= 0 {
		maxResults = defaultMaxSearchResults
	}
	maxFileBytes := options.MaxFileBytes
	if maxFileBytes <= 0 {
		maxFileBytes = defaultTextSearchFileBytes
	}

	results := make([]models.SearchResult, 0, 64)
	query := options.Query

	walkFn := func(abs string, d iofs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(results) >= maxResults {
			return errStopSearch
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if _, ok := textSearchExtensions[strings.ToLower(filepath.Ext(d.Name()))]; !ok {
			return nil
		}

		rel, err := filepath.Rel(startAbs, abs)
		if err != nil {
			return nil
		}
		logical := path.Join(rootLogical, filepath.ToSlash(rel))

		matches, err := fs.matchTextFile(abs, query, maxFileBytes)
		if err != nil {
			return nil
		}
		for _, m := range matches {
			results = append(results, models.SearchResult{
				Path:         logical,
				AbsolutePath: abs,
				Name:         d.Name(),
				Type:         models.EntryTypeFile,
				Size:         info.Size(),
				Modified:     info.ModTime(),
				Line:         m.line,
				LineText:     m.text,
			})
		}
		return nil
	}

	err = filepath.WalkDir(startAbs, walkFn)
	if errors.Is(err, errStopSearch) {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	return results, nil
}

type lineMatch struct {
	line int
	text string
}

func (fs *LinuxFilesystem) matchTextFile(abs, query string, maxBytes int) ([]lineMatch, error) {
	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buf := make([]byte, maxBytes)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return nil, err
	}
	buf = buf[:n]

	if bytes.IndexByte(buf, 0) >= 0 {
		return nil, nil
	}
	if !utf8.Valid(buf) {
		return nil, nil
	}

	matches := make([]lineMatch, 0)
	lineNo := 1
	for len(buf) > 0 {
		idx := bytes.IndexByte(buf, '\n')
		var line []byte
		if idx < 0 {
			line = buf
			buf = nil
		} else {
			line = buf[:idx]
			buf = buf[idx+1:]
		}
		if bytes.Contains(line, []byte(query)) {
			matches = append(matches, lineMatch{line: lineNo, text: truncateText(string(line), maxSearchLineBytes)})
		}
		lineNo++
	}
	return matches, nil
}

func truncateText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
