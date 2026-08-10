# Server Git Package (`src/server/git/`)

This package provides Git repository detection and branch status resolution.

---

## Provider Specification

- **Interface (`git.go`)**:

  ```go
  type Provider interface {
      GetGitInfo(ctx context.Context, dir string) (models.GitInfo, error)
  }
  ```

- **Linux Implementation (`git_linux.go`)**:
  - Traverses directory ancestry to discover `.git` repositories.
  - Resolves active branch name (`git symbolic-ref --short HEAD` or reading `.git/HEAD`).
  - Evaluates dirty/clean repository status via `git status --porcelain`.
  - Suppresses error output and returns clean `is_repo = false` fallback structs for non-git directories.
