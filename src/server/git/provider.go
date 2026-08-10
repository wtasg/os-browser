package git

import (
	"context"

	"github.com/wtasg/os-browser/src/server/models"
)

type Provider interface {
	// RepositoryInfo reports Git status for the given absolute physical path.
	// A definitive non-repository yields GitInfo{IsGitRepository:false} with nil
	// error; when git itself is unavailable it yields nil info and nil error so
	// browsing is never blocked (plan.md §34).
	RepositoryInfo(ctx context.Context, path string) (*models.GitInfo, error)
}
