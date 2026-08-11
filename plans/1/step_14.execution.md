# Step 14 Execution Log: Backend Integration Tests

Status: **Complete** — Date: 2026-08-10

## What This Step Adds

Step 14 rounds out backend coverage and — critically — enforces the Definition-of-Done item that was previously only implied: **"No filesystem mutation endpoint exists"** (plan.md §21, §47, §50). It also closes the last task-1 gap: verifying the recent-files list is bounded and newest-first at the HTTP layer.

Prior steps already covered most of task 1's surface (health, root/list/stat/read, traversal, pagination via `TestListPagination`, search/text-search, recent validation, disks/network/git), and tasks 2–3 (filesystem temp-dir tests, git temp-repo detection) were handled in steps 04/05/08. This step confirmed those still hold and added what was genuinely missing.

## Changed Files

- `src/server/api/safety_test.go` (new) — three focused tests:
  - `TestNoDestructiveFilesystemRoutes`: every `/api/filesystem/*` endpoint × {POST, PUT, PATCH, DELETE} must be rejected (≥400) **and** the filesystem tree must be byte-identical afterward. This is the §21/§47/§50 enforcement test.
  - `TestReadOnlyVerbsOnly`: GET and HEAD are served on the full filesystem route surface (no read-only route silently missing).
  - `TestErrorBodiesAreStructured`: all failure paths (traversal, missing file, bad pagination, unknown route) return the unified `{error: {code, message}}` JSON shape.
- `src/server/api/providers_test.go` — `fakeStore.ListRecent` now honors `limit` (mirroring `PostgresStore`), and new `TestRecentListOrderedBounded` asserts the API returns the store's newest-first order capped at `?limit=2`.
- `src/server/api/server.go` — added a `/` catch-all route returning the structured JSON 404. **Why:** the stdlib mux's default 404 is plain text (`404 page not found`), which violated the project's unified error contract (§44). This one-liner makes every response path JSON-consistent. It does not weaken the read-only guarantee — a mutating verb on a registered path still gets 405 from the mux before any handler runs.

## Verification

- New tests pass (see run output); full `go test ./src/server/...` green (incl. live-Postgres `database` package).
- `go vet ./...` clean; `gofmt` clean.
- **No test modifies the real home directory.** Audit of every `*_test.go` reference to `UserHomeDir`/`/home/user`:
  - `config_test.go` only *reads* `os.UserHomeDir()` to assert the config default;
  - `websocket/poller_test.go` uses `/home/user` as an opaque fixture string for a fake disk device;
  - `database/database_test.go` inserts recent-file *rows* into the test DB with `/home/user/*` as plain path strings — no filesystem I/O.
  - All filesystem tests use `t.TempDir()`.
- **No destructive endpoint exists**: the router registers only read-only GET handlers plus `POST /api/recent` and `PUT /api/settings`, both of which write to the *database*, never the filesystem (path validated through `fs.Stat` first). Now enforced by test.

## Notes for Next Steps

- Step 15 (frontend) can rely on the structured `{error: {code, message}}` contract even for unknown routes now.
- The `error` body shape is asserted structurally in tests; if the error format ever changes, `TestErrorBodiesAreStructured` fails loudly.
