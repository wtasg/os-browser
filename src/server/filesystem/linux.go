package filesystem

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"

	"github.com/wtasg/os-browser/src/server/models"
)

const (
	DefaultPageSize = 100
	MaxPageSize     = 1000
)

type LinuxFilesystem struct {
	root string
}

func New(root string) (*LinuxFilesystem, error) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}
	realRoot = filepath.Clean(realRoot)

	info, err := os.Stat(realRoot)
	if err != nil {
		return nil, fmt.Errorf("stat root: %w", err)
	}
	if !info.IsDir() {
		return nil, ErrNotDirectory
	}
	return &LinuxFilesystem{root: realRoot}, nil
}

func (fs *LinuxFilesystem) Root() string {
	return fs.root
}

func (fs *LinuxFilesystem) List(ctx context.Context, logical string, options models.ListOptions) (models.DirectoryListing, error) {
	if err := ctx.Err(); err != nil {
		return models.DirectoryListing{}, err
	}

	abs, err := fs.resolve(logical)
	if err != nil {
		return models.DirectoryListing{}, err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return models.DirectoryListing{}, err
	}
	if !info.IsDir() {
		return models.DirectoryListing{}, ErrNotDirectory
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return models.DirectoryListing{}, err
	}

	items := make([]models.FileInfo, 0, len(entries))
	for _, entry := range entries {
		fi, err := fs.entryInfo(abs, logical, entry)
		if err != nil {
			continue
		}
		items = append(items, *fi)
	}

	return fs.paginate(items, options), nil
}

func (fs *LinuxFilesystem) entryInfo(parentAbs, parentLogical string, entry fs.DirEntry) (*models.FileInfo, error) {
	childAbs := filepath.Join(parentAbs, entry.Name())

	lst, err := os.Lstat(childAbs)
	if err != nil {
		return nil, err
	}

	fi := &models.FileInfo{
		Name:         entry.Name(),
		Path:         path.Join(parentLogical, entry.Name()),
		AbsolutePath: childAbs,
		Size:         lst.Size(),
		Modified:     lst.ModTime(),
	}

	switch {
	case lst.IsDir():
		fi.Type = models.EntryTypeDirectory
	case lst.Mode().IsRegular():
		fi.Type = models.EntryTypeFile
	case lst.Mode()&os.ModeSymlink != 0:
		fi.Type = models.EntryTypeSymlink
		if target, err := os.Readlink(childAbs); err == nil {
			fi.SymlinkTarget = target
		}
	default:
		fi.Type = models.EntryTypeSpecial
	}

	return fi, nil
}

func (fs *LinuxFilesystem) paginate(items []models.FileInfo, options models.ListOptions) models.DirectoryListing {
	pageSize := options.PageSize
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}

	if len(items) <= pageSize && options.Cursor == "" {
		return models.DirectoryListing{Items: items}
	}

	offset := 0
	if options.Cursor != "" {
		offset, _ = strconv.Atoi(options.Cursor)
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return models.DirectoryListing{HasMore: false}
	}

	end := offset + pageSize
	if end > len(items) {
		end = len(items)
	}
	hasMore := end < len(items)

	next := ""
	if hasMore {
		next = strconv.Itoa(end)
	}
	return models.DirectoryListing{Items: items[offset:end], NextCursor: next, HasMore: hasMore}
}

func (fs *LinuxFilesystem) Stat(ctx context.Context, logical string) (*models.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	abs, err := fs.resolve(logical)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}

	fi := fs.fileInfoFromInfo(logical, abs, info)
	if info.IsDir() {
		if entries, err := os.ReadDir(abs); err == nil {
			n := len(entries)
			fi.ChildrenCount = &n
		}
	}
	return fi, nil
}

func (fs *LinuxFilesystem) fileInfoFromInfo(logical, abs string, info os.FileInfo) *models.FileInfo {
	fi := &models.FileInfo{
		Name:         path.Base(logical),
		Path:         logical,
		AbsolutePath: abs,
		Size:         info.Size(),
		Modified:     info.ModTime(),
	}

	switch {
	case info.IsDir():
		fi.Type = models.EntryTypeDirectory
	case info.Mode().IsRegular():
		fi.Type = models.EntryTypeFile
	case info.Mode()&os.ModeSymlink != 0:
		fi.Type = models.EntryTypeSymlink
		if target, err := os.Readlink(abs); err == nil {
			fi.SymlinkTarget = target
		}
	default:
		fi.Type = models.EntryTypeSpecial
	}

	return fi
}

func (fs *LinuxFilesystem) Read(ctx context.Context, logical string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	abs, err := fs.resolve(logical)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrNotFile
	}

	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (fs *LinuxFilesystem) Search(ctx context.Context, options models.SearchOptions) ([]models.SearchResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}
