# Step 08: Git Provider

## Objective

Implement read-only Git repository detection and status behind a platform-neutral interface.

## References

- plan.md: §15 (Git Detection), §34 (Git Detection Details)

## Prerequisites

- plans/step_03.md (filesystem path handling)

## Tasks

1. Define the interface + types in `src/server/git/provider.go`:
   ```go
   type Provider interface {
       RepositoryInfo(ctx context.Context, path string) (*GitInfo, error)
   }

   type GitInfo struct {
       IsGitRepository  bool
       RepositoryRoot   string
       Branch           string
       WorkingTreeClean bool
   }
   ```

2. Implement `src/server/git/linux_provider.go`:
   - Walk up from the given path to find the nearest `.git` directory/root.
   - Read `.git/HEAD` to determine the current branch (ref: refs/heads/<branch>; handle detached HEAD by reporting the commit or `(detached)`).
   - Determine working-tree cleanliness by reading `git status --porcelain` output (invoke `git` read-only with `--no-pager` and safe flags) OR by comparing index/worktree via plumbing if a library is used.
     - Safety: only read-only commands. Never expose commit/checkout/reset/pull/push/branch/merge.
     - If `git` is unavailable or fails, return `IsGitRepository: false` and a nil error (or omit info) — Git must never block browsing (plan.md §34).
   - Cache repository roots per walk to avoid expensive recursion on large trees.

3. If a Git library is used, ensure it is used read-only and not exposed through the API.

4. Tests: create temporary git repositories (init + commits + dirty working tree) with `t.TempDir()` and verify branch/clean/dirty detection. Skip if git is unavailable in the environment.

## Acceptance Criteria

- Repos are detected, branch is reported, and clean/dirty state is correct.
- Non-repos return `IsGitRepository: false` without error.
- Only read-only Git operations are ever executed.
- `go test` passes for git detection.
