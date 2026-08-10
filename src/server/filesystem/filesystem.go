package filesystem

import (
	"context"
	"io"

	"github.com/wtasg/os-browser/src/server/models"
)

type Filesystem interface {
	Root() string
	List(ctx context.Context, path string, options models.ListOptions) (models.DirectoryListing, error)
	Stat(ctx context.Context, path string) (*models.FileInfo, error)
	Read(ctx context.Context, path string) (io.ReadCloser, error)
	Search(ctx context.Context, options models.SearchOptions) ([]models.SearchResult, error)
}
