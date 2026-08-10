# Server Filesystem Package (`src/server/filesystem/`)

This package implements the read-only filesystem provider interface (`Filesystem`), path boundary validation (`withinRoot`), file statting/reading, directory search engines, and file change watchers.

---

## Filesystem Interface (`filesystem.go`)

```go
type Filesystem interface {
    Root() string
    List(ctx context.Context, opts models.ListOptions) (models.ListResponse, error)
    Stat(ctx context.Context, path string) (models.FileInfo, error)
    Read(ctx context.Context, path string) (io.ReadCloser, error)
    Search(ctx context.Context, opts models.SearchOptions) ([]models.SearchResult, error)
}
```

---

## Security Boundary & Path Traversal Guards (`path.go`)

- **Root Resolution**: `Root()` resolves to `/home/$USER`.
- **`CleanPath(target)`**: Converts incoming logical paths into clean slash representations, stripping redundant slashes and resolving `.` and `..` segments.
- **`withinRoot(target)`**: Evaluates target paths against the root boundary.
  1. Computes absolute target path: `filepath.Join(root, target)`.
  2. Verifies prefix containment: `filepath.Rel(root, target)`.
  3. Evaluates real physical path via `filepath.EvalSymlinks(target)` to ensure symlinks inside `/home/$USER` pointing outside the home directory (e.g. `/home/user/link -> /etc/passwd`) are strictly rejected.

---

## Package Files

- **`filesystem.go`**: Interface declaration and helper constructors.
- **`linux.go`**: Linux filesystem provider implementation (`LinuxProvider`) handling file reading, statting, and direct child count calculations.
- **`path.go`**: Path cleaning, containment checking, and symlink security validation.
- **`search.go`**: Directory walker executing filename/path pattern matching (`Search`) and content regex/substring scanning (`TextSearch`).
- **`watcher.go`**: File change watcher tracking filesystem changes and broadcasting `filesystem.changed` events to the WebSocket hub.
