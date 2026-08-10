package filesystem

import (
	"context"
	"errors"
	"fmt"
	iofs "io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/wtasg/os-browser/src/server/models"
)

const (
	defaultMaxSearchResults    = 1000
	defaultTextSearchFileBytes = 512 << 10
)

var errStopSearch = errors.New("search limit reached")

func (fs *LinuxFilesystem) Search(ctx context.Context, options models.SearchOptions) ([]models.SearchResult, error) {
	if strings.TrimSpace(options.Query) == "" {
		return nil, fmt.Errorf("search: empty query")
	}
	if options.TextSearch {
		return fs.textSearch(ctx, options)
	}
	return fs.filenameSearch(ctx, options)
}

func (fs *LinuxFilesystem) filenameSearch(ctx context.Context, options models.SearchOptions) ([]models.SearchResult, error) {
	startAbs, rootLogical, err := fs.searchStart(ctx, options)
	if err != nil {
		return nil, err
	}

	maxResults := options.MaxResults
	if maxResults <= 0 {
		maxResults = defaultMaxSearchResults
	}

	results := make([]models.SearchResult, 0, 64)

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

		rel, err := filepath.Rel(startAbs, abs)
		if err != nil {
			return nil
		}
		logical := path.Join(rootLogical, filepath.ToSlash(rel))

		if !strings.Contains(d.Name(), options.Query) && !strings.Contains(logical, options.Query) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}
		fi := fs.fileInfoFromInfo(logical, abs, info)
		results = append(results, searchResultFromFileInfo(fi))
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

func (fs *LinuxFilesystem) searchStart(ctx context.Context, options models.SearchOptions) (string, string, error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}

	rootLogical := options.Root
	if rootLogical == "" {
		rootLogical = "/"
	}

	startAbs, err := fs.resolve(rootLogical)
	if err != nil {
		return "", "", err
	}

	info, err := os.Stat(startAbs)
	if err != nil {
		return "", "", err
	}
	if !info.IsDir() {
		return "", "", ErrNotDirectory
	}
	return startAbs, rootLogical, nil
}

func searchResultFromFileInfo(fi *models.FileInfo) models.SearchResult {
	return models.SearchResult{
		Path:         fi.Path,
		AbsolutePath: fi.AbsolutePath,
		Name:         fi.Name,
		Type:         fi.Type,
		Size:         fi.Size,
		Modified:     fi.Modified,
	}
}
