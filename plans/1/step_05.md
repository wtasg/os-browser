# Step 05: Search (Filename and Text)

## Objective

Implement the two search capabilities from plan.md §12 inside the filesystem package.

## References

- plan.md: §12 (File Search), §32 (File Reading), §34 (Git Detection Details), §39 (Testing)

## Prerequisites

- plans/step_03.md (filesystem root + path validation)

## Tasks

1. Filename/path search (`find`-like):
   - Walk the exposed root using `filepath.WalkDir`.
   - Match name or path substring.
   - Respect the filesystem root and symlink policy (do not follow unsafe symlinks out of the root).
   - Return `[]SearchResult` with path, name, type, size, modified time.
   - Bound the traversal (max results, cancellable via `ctx`).

2. Text search (`grep`-like):
   - Initially only `txt`, `md`, and explicitly supported source/text extensions (plan.md §12).
   - Skip binary files and files that fail to decode (UTF-8/invalid encoding) gracefully.
   - Handle unreadable files gracefully (skip or report per-file error).
   - Bounded read: do not read entire multi-gigabyte files; cap per-file bytes and total results.
   - Return `path:line` matches per plan.md §12.

3. Put search logic in `src/server/filesystem/search.go` (filename) and `textsearch` (text) as separate files within the package.

4. Tests in a temp directory:
   - Filename search finds expected files.
   - Text search finds expected `path:line` results.
   - Binary/excluded files are not read as text.
   - Search cannot escape the root (symlink + traversal cases).
   - Large-file bounding behaves as configured.

## Acceptance Criteria

- Both search functions return structured results and respect limits.
- Text search never reads binary files recursively.
- No search path can escape the filesystem root.
- Tests pass under `go test ./src/server/...`.
