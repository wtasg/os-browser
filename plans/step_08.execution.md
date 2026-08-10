# Step 08 Execution Log: Git Provider

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

The UI needs a per-directory Git indicator — `my-project [git] [main • clean]` (plan §15/§34) — but §34 is explicit that Git integration must *never* prevent or slow normal browsing, and §15 forbids exposing any mutating Git operation. This step builds the read-only detection/status provider: walk-up `.git` discovery with caching (no expensive recursion), branch from `.git/HEAD`, and clean/dirty from a strictly read-only `git status --porcelain`, with every failure path degrading to "omit Git info" rather than an error.

## What Changed (see git log for the diff)

- `src/server/git/provider.go` (new): `Provider` interface (`RepositoryInfo(ctx, path)`), reusing `models.GitInfo` from step 03.
- `src/server/git/linux_provider.go` (new): `LinuxProvider` (`New`, `RepositoryInfo`, `nearestRoot` + cache, `resolveGitDir`, `branchFromHead`, `workingTreeClean`, `gitSafeEnv`, `hasGitMarker`, `gitAvailable`).
- `src/server/git/linux_provider_test.go` (new): 11 test functions using real `git init`/commit/worktree fixtures.

## The WHY Behind Each Decision

1. **`models.GitInfo` is reused, not redefined.** Step 03 already defined `GitInfo` with exactly the §34 fields (`is_git_repository`, `repository_root`, `branch`, `working_tree_clean`), and it's the field type of `FileInfo.Git`. A second `git.GitInfo` would mean a mapping layer at the API boundary for zero benefit; the git provider produces the wire type directly.

2. **Walk-up `.git` discovery is pure filesystem work — no subprocess.** `nearestRoot` stats `.git` on each ancestor using `Lstat` (so a worktree's `.git` *file* counts too). This is cheap and never touches git itself, which is exactly §34's "determine the nearest repository root efficiently". The starting path is documented as an absolute physical path; the filesystem layer already resolved logical→physical in step 03.

3. **The root cache makes repeat lookups O(1) in the common case.** `roots` maps dir→root, with `""` as the "no repo at or above" marker. A cached marker on a parent short-circuits the walk for every child, so listing a deep tree triggers the walk once per uncached branch, not per entry. The map is bounded (cleared past 8192 entries) and mutex-guarded. Documented trade-off: a repo *created* inside a previously-cached "no repo" directory is stale until the cache clears — an acceptable cost for a browser view, same trade-off as the disk/network sysfs reads.

4. **Branch comes from `.git/HEAD`, never from git.** `ref: refs/heads/<name>` → `<name>`. A raw commit hash (detached HEAD) → `(detached)`, per §34's "report the commit or (detached)". Worktrees/submodules are handled by `resolveGitDir`: `.git` as a file → parse `gitdir:` (relative paths joined to the repo root) → read HEAD from the resolved gitdir. The linked-worktree test proves the `.git`-file path end-to-end.

5. **Clean/dirty is `git status --porcelain` with belt-and-braces read-only flags.** `git -c color.ui=never -C <root> --no-pager status --porcelain`: `--no-pager`/`color.ui=never` kill pager/color, `-C` pins the work tree. `--porcelain` is a stable, parse-free format: empty output = clean, any line (including `??` untracked) = dirty. Porcelain doesn't need color/quoting to determine emptiness, so no locale forcing is required.

6. **`gitSafeEnv` strips inherited `GIT_*` variables and forces safe behavior.** If the server process inherits `GIT_DIR`, `GIT_WORK_TREE`, or `GIT_INDEX_FILE`, `git -C <root>` would silently operate on the *wrong* repository — a correctness and security foot-gun. The subprocess env drops every `GIT_*` variable, then forces `GIT_TERMINAL_PROMPT=0` (no credential prompts, ever) and `GIT_OPTIONAL_LOCKS=0` (read-only commands never take optional index locks). `TestGitSafeEnv` pins this.

7. **Timeout so a pathological repo can't hang a directory listing.** `workingTreeClean` wraps the command in `context.WithTimeout` (default 5s). A huge repo where `git status` exceeds the budget aborts the walk — the subprocess is killed and Git info is omitted, exactly the "never block browsing" requirement.

8. **Every failure mode returns "omit", never an error.** `git` binary missing (`LookPath`) → `nil, nil`. `.git` marker found but HEAD unreadable or status fails → `nil, nil`. A definitive non-repo (walk to `/` finds nothing) → `GitInfo{IsGitRepository:false}, nil`. §34's "If Git is unavailable, simply omit Git information" and the task's "return IsGitRepository: false and a nil error (or omit info)" are both satisfied, and the API can distinguish "definitively not a repo" from "no git here".

9. **No Git library, no plumbing.** Invoking `git` once per uncached repo is simpler, better-tested, and provably read-only (`status` + `rev-parse`-free logic) versus linking go-git and auditing its read-only surface — satisfying "read-only and never exposed through the API" trivially, since the provider only ever returns a `GitInfo`.

## Verification

- `go vet ./...` — clean.
- `go test ./src/server/git/` — 11 tests pass against real `git init` fixtures: non-repo, clean, dirty (modified + untracked), subdirectory walk-up, detached HEAD, file path inside repo, linked worktree, cache hits for both repo and no-repo, env sanitization, git-unavailable omission, cancelled context.
- Full `go test ./src/server/...` — 65 tests pass (config 7, disk 9, filesystem 27, git 11, network 11).
- `go build ./...` — pass; `server.exe` removed after build.

## Notes for Next Steps

- Integration (step 09/10): the filesystem `List`/`Stat` handlers should call `RepositoryInfo` per directory entry *sparingly* — prefer attaching Git info only when listing a directory, since the per-dir cache makes sibling lookups cheap; consider a config toggling Git info on/off.
- `RepositoryRoot` is the absolute physical path; if the API must expose a logical (root-relative) form for navigation, convert it at the API layer using the filesystem root, not here.
- The 5s timeout and 8192-entry cache bound are package constants; both are reasonable candidates for config keys later.
