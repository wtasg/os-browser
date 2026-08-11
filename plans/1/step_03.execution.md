# Step 03 Execution Log: Filesystem Interface and Path Security

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

Step 03 establishes the single most security-critical abstraction in the project: the filesystem layer that must guarantee the app can only ever read inside `/home/$USER`. Everything else (REST handlers, frontend) sits on top of this. Getting the path-boundary logic right here means no later layer needs to re-derive safety — handlers simply depend on the `Filesystem` interface and never see an unvalidated path.

## What Changed (files / functions — see git log for the diff)

- `src/server/models/models.go` (new): `EntryType`, `FileInfo`, `DirectoryListing`, `ListOptions`, `SearchOptions`, `SearchResult`, `GitInfo` — the shared data contract between server and API/frontend.
- `src/server/filesystem/filesystem.go` (new): `Filesystem` interface — `Root`, `List`, `Stat`, `Read`, `Search`.
- `src/server/filesystem/linux.go` (new): `LinuxFilesystem` + `New`, `entryInfo`, `fileInfoFromInfo`, `paginate`, `List`, `Stat`, `Read`, `Search` (stub → step 05).
- `src/server/filesystem/filesystem_test.go` (new): smoke tests (resolve happy/traversal/symlink, list/stat/read, pagination).

## The WHY Behind Each Decision

1. **Logical root-relative paths as the API currency (plan §33).** The frontend never deals with absolute OS paths — it sends `/`, `Documents`, `Documents/report.pdf`. The Linux impl alone maps logical → absolute. This makes the boundary trivially enforceable: there is exactly one entry point (`resolve`) that converts untrusted input to a filesystem path, and it is the only place that must be audited. Handlers can never accidentally pass a raw path through.

2. **Reject `.`/`..`/empty components instead of silently cleaning (plan §4).** Cleaning `a/../b` to `b` is "safe" but hides the client's intent and expands the attack surface (encoded variants, etc.). Strict rejection is simpler to reason about and test: if a component is `""`, `.`, or `..`, we return `ErrInvalidPath`. Lenient normalization was deliberately not chosen because ambiguity is a security bug factory.

3. **Two-phase boundary check — lexical *and* real (plan §4).** Phase 1: after joining, `filepath.Rel` proves the path is lexically inside the root. Phase 2: `filepath.EvalSymlinks` resolves every component (including intermediate symlink dirs), then the same `Rel` check proves the *real* path is still inside the root. A symlink pointing at `/etc` passes phase 1 but fails phase 2 → `ErrOutsideRoot`. This is defense-in-depth: no single bug lets a path escape.

4. **Root is stored already symlink-resolved.** `New()` runs `EvalSymlinks` on the configured root, so `fs.root` is the real path. Both containment checks compare against real paths — otherwise a symlinked home directory would make every boundary comparison inconsistent. Root validation (must exist, must be a dir) lives here too, mirroring config validation in step 02.

5. **`List` uses `Lstat` per entry, never `EvalSymlinks` on children (plan §3/§5).** Listing must handle broken symlinks and files that vanish mid-listing without failing the whole directory. `os.ReadDir` gives dirents (which exist even for broken links); `Lstat` + `Readlink` classifies each without following it. Child symlinks are reported (with their target string) but never dereferenced during listing — and if the user tries to `Stat`/`Read` a symlink that points outside the root, `resolve` blocks it. So the listing is robust and the boundary still holds.

6. **Cursor pagination as an opaque integer offset (plan §11).** Small dirs return complete data (frontend sorts, per §10); dirs over the page size (default 100, cap 1000) return `next_cursor`/`has_more`. An offset cursor was chosen over `?page=` because the frontend sorts — a naive page number is stable only if the backend order never changes, whereas an explicit cursor makes "here is where you continue" unambiguous. The frontend is told (via `has_more`) that ordering is only partial for streamed data (§31).

7. **`Search` is a stub returning `ErrNotImplemented` (plan §36).** The interface must exist now (handlers depend on the interface, not the impl), but search is step 05's scope. A clear "not implemented" error is honest and testable — no fake functionality.

8. **`Stat` computes directory children count with one `ReadDir` (plan §7).** Direct children count satisfies the details panel without recursive traversal ("do not perform expensive recursive calculations"). No recursion anywhere in this package.

9. **`Read` opens with `os.Open` and only for regular files.** No write path exists anywhere in the package. `ErrNotFile` prevents reading directories as files. Bounded reads (large files) are deferred to the API layer (step 10, plan §32) so the primitive stays composable (`io.ReadCloser`).

10. **`EntryType` as a closed set (`directory|file|symlink|special`).** A symlink is its own type rather than a flag so the frontend can render targets distinctly; "special" absorbs sockets/FIFOs/devices so nothing leaks as an unexpected type.

## Verification

- `go vet ./...` clean.
- `go test ./src/server/filesystem/` — 5/5 pass (happy path, traversal rejection, symlink escape blocked, list/stat/read, pagination 100/100/50).
- `go build ./...` and full `go test ./...` pass.
- Exhaustive security matrix (encoded traversal, symlink chains, dangling links) is step 04.
