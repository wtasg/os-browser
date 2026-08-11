# Step 03: Filesystem Interface and Path Security

## Objective

Define the filesystem abstraction and its Linux implementation, with strict path validation and symlink-safe boundary enforcement rooted at `/home/$USER`.

## References

- plan.md: §3 (Core Safety Requirement), §4 (Filesystem Security Boundary), §5 (Filesystem Capabilities), §23 (Backend Architecture), §33 (Path Representation)

## Prerequisites

- plans/step_01.md, plans/step_02.md

## Tasks

1. Define the interface in `src/server/filesystem/filesystem.go`:

   ```go
   type Filesystem interface {
       Root() string
       List(ctx context.Context, path string, options ListOptions) (DirectoryListing, error)
       Stat(ctx context.Context, path string) (FileInfo, error)
       Read(ctx context.Context, path string) (io.ReadCloser, error)
       Search(ctx context.Context, options SearchOptions) ([]SearchResult, error)
   }
   ```

   Data structs: `FileInfo`, `DirectoryListing`, `ListOptions` (pagination/cursor), `SearchOptions`, `SearchResult`. Put shared types in `src/server/models`.

2. Implement `src/server/filesystem/path.go`:
   - Normalize incoming logical paths (frontend uses root-relative paths like `Documents/report.pdf`; map to `root/Documents/report.pdf`).
   - Reject path traversal (`..`, `.`, `//`, encoded variants, absolute paths that escape).
   - Resolve symlinks with `filepath.EvalSymlinks` and verify the resolved path remains within the root.
   - Provide a single safe-entry function that returns a validated absolute path or an error; never return an unvalidated path.

3. Implement `src/server/filesystem/linux.go`:
   - `List`: read directory entries, stat each (with bounded effort; handle broken symlinks and disappearing files gracefully), return entries with name/type/size/modified.
   - `Stat`: single-entry stat with metadata.
   - `Read`: open with `os.Open` (read-only). Never open for writing.
   - Use `golang.org/x/sys/unix` only if actually needed; prefer the standard library where possible.
   - Pagination/cursor support for ~100+ entry directories (plan.md §11) — define the mechanism here, wire into the API later.

4. Filesystem types: directories, regular files, symlinks (report target), special files.

## Acceptance Criteria

- `Root()` returns the configured home root.
- Path traversal and symlink escapes are rejected (verified by tests in a later step, but the logic must exist here).
- Every filesystem operation is strictly read-only; no write/delete/create API exists anywhere.
- All paths returned to callers are normalized and inside the root.
