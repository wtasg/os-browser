# Step 10 Execution Log: REST API (Filesystem)

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

The frontend (25002) talks to the backend (25001) over HTTP (§28). Browsing, reading, and searching the filesystem needs a REST surface with a consistent structured error model (§30), validated paths (§10), pagination for large directories, and bounded reads. This step builds that surface on top of the step-03 `Filesystem` interface — never the Linux implementation — so the security boundary from steps 03–04 holds at the HTTP layer too.

## What Changed (see git log for the diff)

- `src/server/api/errors.go` (new): `ErrorResponse`/`ErrorBody`, six error codes, `mapError` (Go error → code + HTTP status), `writeError`, `writeBadRequest`, `writeJSON`.
- `src/server/api/server.go` (new): `Server` (depends on the `filesystem.Filesystem` interface + a two-method `databasePinger` interface), `Option` set, `defaultReadLimit` (1 MiB), `Handler()` route wiring (Go 1.22 method patterns), `withCORS` middleware, `handleHealth`.
- `src/server/api/filesystem.go` (new): `handleRoot`, `handleList`, `handleStat`, `handleRead`, `handleSearch`, `handleTextSearch`, `readResponse`, `searchResponse`, `readLimited`, `parseSearch`.
- `src/server/api/api_test.go` (new): 18 test functions against a real `LinuxFilesystem` rooted at `t.TempDir()` via `httptest`.

## The WHY Behind Each Decision

1. **Handlers depend on interfaces, not implementations (§23).** The API server knows `filesystem.Filesystem` (step 03) and a local `databasePinger` (just `Ping`, keeping health decoupled from the database package). Compile-time, the HTTP layer has zero knowledge of `LinuxFilesystem`.

2. **Structured errors mirror §30 exactly** — `{"error":{"code","message","path"}}`. `mapError` orders checks deliberately: `os.ErrNotExist` → `not_found`/404, `os.ErrPermission` → `permission_denied`/403, `filesystem.ErrInvalidPath`/`ErrOutsideRoot` → `invalid_path`/400, `ErrNotDirectory`/`ErrNotFile` → `bad_request`/400. Unknown errors degrade to `internal`/500 with a generic message — no internal details or stack traces leak to the client.

3. **Go 1.22 method-pattern routes** (`GET /api/...`) reject wrong methods with 405 automatically — no per-handler method checks, no framework.

4. **CORS is an allowlist, not a wildcard (§28).** Defaults allow `http://localhost:25002` and `http://127.0.0.1:25002` (Vite binds 127.0.0.1 by default); overridable via `WithAllowedOrigins`. The origin header is echoed only for allowed origins with `Vary: Origin`; preflights get methods/headers and a 204. A disallowed origin receives no CORS headers (tested) — the browser enforces the boundary.

5. **`/api/filesystem/root` returns both logical (`/`) and physical (`Root()`) roots** per the step-03 logical/physical split — the client displays the logical tree; the backend keeps the physical boundary.

6. **List passes `path`, `cursor`, `page_size` through to the provider.** Normal dirs come back complete; big dirs paginate via the existing cursor mechanism with `items`/`next_cursor`/`has_more`. The handler only validates `page_size` is a non-negative integer → 400; clamping and cursor semantics stay in the filesystem package.

7. **Read is bounded with an explicit truncation signal.** `handleRead` first `Stat`s (confirms type, gives total `size`), then reads at most `readLimit+1` bytes via `io.ReadFull`. `truncated: true` when the file exceeds the limit; content is the first `readLimit` bytes. A file that vanishes between `Stat` and `Read` surfaces as `not_found` via `errors.Is`. Binary content becomes U+FFFD in JSON — acceptable for a text-preview endpoint.

8. **Search/text-search share one `parseSearch` helper.** Both validate `query` non-empty (→ `bad_request`) and default `root` to `/` (search results are therefore root-slash-prefixed, matching the provider's convention). Malformed `max_results`/`max_file_bytes` reject with 400 rather than being silently ignored.

9. **Health never fails because an optional subsystem is down.** It always returns 200 with `status: ok`; when a DB is wired in it adds `database: ok|error` under a 2s timeout.

10. **Tests run the real security surface end-to-end.** `httptest` + `filesystem.New(t.TempDir())` exercises Go's URL decoding: `..%2f..` is decoded by net/http then rejected by `resolve()` → `invalid_path` — exactly the client-facing attack we must prove safe. The suite covers pagination (150 files, 50/page, cursor follow), truncation (4 KiB limit vs 10 KiB file), nested logical paths, and CORS allow/disallow. Two initial failures were wrong test expectations, not code bugs: search paths are root-prefixed (`/a.txt`) and `.` is an `invalid_path`; the "read a directory" case uses a real directory → `ErrNotFile` → `bad_request`.

## Verification

- `go vet ./...` — clean.
- `go build ./...` — pass; `server.exe` removed.
- `go test ./src/server/api/` — 18 tests pass.
- Full `go test ./src/server/...` — pass (api 18, config, database, disk, filesystem, git, network).

## Notes for Next Steps

- Step 11 assembly can now construct `LinuxFilesystem`, `api.NewServer` (with `WithDatabase(store)`), and serve `s.Handler()`; CORS origins should come from config, not the hardcoded defaults.
- Later API surfaces (disks/network/git/recent/settings/WebSocket) mount onto the same mux inside `Handler()`.
- Read is JSON text only; binary previews (§14) belong in a later, content-type-aware step.
