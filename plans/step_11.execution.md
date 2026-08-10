# Step 11 Execution Log: REST API (Disks, Network, Git, Recent, Settings)

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

Step 10 built the filesystem REST surface. This step completes the REST API (plan.md §21) with the remaining endpoints: disks, network, git, recent files, and settings. It follows the same structured error model and validation discipline from step 10, and keeps every handler dependent on provider/store **interfaces** (§46) rather than Linux implementations.

## What Changed (see git log for the diff)

- `src/server/database/database.go` — added `ListSettings` to the `Store` interface.
- `src/server/database/settings.go` — `PostgresStore.ListSettings` (`SELECT key, value FROM user_settings`).
- `src/server/database/database_test.go` — `TestListSettings` (integration against postgres).
- `src/server/api/errors.go` — `codeUnavailable`; `errStoreUnavailable` → 503.
- `src/server/api/server.go` — `store` upgraded from the local `databasePinger` to `database.Store`; new fields/options `WithDisks`, `WithNetwork`, `WithGit`; routes wired.
- `src/server/api/disks.go` (new) — `GET /api/disks` with `in_root` navigation guard (§19).
- `src/server/api/network.go` (new) — interfaces/connections/bluetooth/usb endpoints.
- `src/server/api/git.go` (new) — `GET /api/git/info` with validated path → absolute.
- `src/server/api/recent.go` (new) — `GET/POST /api/recent` with root-boundary validation.
- `src/server/api/settings.go` (new) — `GET/PUT /api/settings` backed by `user_settings`.
- `src/server/api/providers_test.go` (new) — fake providers/store, 16 test functions.

## The WHY Behind Each Decision

1. **`GET /api/disks` decorates provider data with `in_root` (§19), never modifying the provider.** A `diskEntry` struct embeds `disk.Disk` so the JSON flattens to the provider's fields plus `in_root`. The navigation guard is computed in the API layer because "is this mount inside the configured root" is inherently an API/root concern, not a device-list concern. The check runs through the *validated* filesystem layer: derive the logical path from the mount point, then `fs.Stat` it — so symlink escapes and out-of-root mounts are never reported navigable, and no existence probe happens outside the root. `/` and `/home` correctly report `in_root:false` for a root of `/home/$USER`.

2. **`POST /api/recent` never trusts the client path (acceptance criterion).** The request body's `path` is validated with `s.fs.Stat` before any write. That single call enforces both containment (traversal → `invalid_path`/400) and existence (missing → `not_found`/404), reusing the step-03 boundary instead of duplicating path logic. `file_type` is accepted as harmless metadata. The response is the updated list with `201 Created` so the UI can refresh in one round trip.

3. **`GET /api/git/info` uses the *resolved* absolute path from the validated `Stat`** (`info.AbsolutePath`), not a naive `root + path` join. The filesystem layer already resolved symlinks and confirmed containment; the git provider then walks up from a physical path that is provably inside the root. Traversal is rejected before the git provider is ever called (tested: the fake records no call). Git-unavailable → provider returns `nil, nil` → response `null` with 200, so browsing is never blocked (§34).

4. **Optional subsystems return clean empty results (acceptance criterion).** Network handlers (and disks) check for a nil provider and respond `[]` with 200 instead of 500. This covers environments/tests where a provider isn't wired, and matches the step-07 contract that Bluetooth/USB already degrade to empty lists when the underlying tooling is absent. No provider is instantiated inside the api package — `NewServer` stays decoupled from Linux implementations (§46); assembly (step 13) is the composition root.

5. **`GET /api/settings` returns the whole settings object; `PUT` merges a JSON body.** This needed a store capability that didn't exist, so `ListSettings` was added to the canonical `database.Store` interface + `PostgresStore` (`SELECT key, value FROM user_settings`). `PUT` decodes `map[string]json.RawMessage`, stores each value verbatim via `SetSetting` (values keep their exact JSON shape), and returns the updated object — the values are JSONB in the DB, so nothing is flattened or stringified. Malformed bodies → `bad_request`/400.

6. **The store field is now `database.Store`, the canonical interface.** The step-10 health handler used a minimal local `databasePinger`; with recent/settings handlers needing the full store, the local interface was replaced by `database.Store` (which still satisfies health's `Ping`). The api layer depends on the interface, never `PostgresStore`. `errStoreUnavailable` → `503 unavailable` handles the (mis)configuration where no store is wired; health still tolerates it by design (§41).

7. **Tests use fakes that are hermetic and cheap.** `fakeStore` embeds `database.Store` (nil) and overrides only the methods the handlers call, so tests don't need a live postgres and don't panic on unused methods. `fakeGit` records the received absolute path, proving both the `root/proj` conversion and that traversal/missing paths never reach the provider.

## Verification

- `go vet ./...` — clean; `go build ./...` — pass.
- `go test ./src/server/api/` — 34 tests pass (18 step-10 + 16 new).
- `go test ./src/server/database/` — passes including the new `TestListSettings` against the live postgres container.
- Full `go test ./src/server/...` — pass (api, config, database, disk, filesystem, git, network).

## Notes for Next Steps

- Step 12 (WebSocket events) mounts `/ws` on the same mux; providers are already on the `Server` struct.
- Step 13 (assembly) will construct `disk.New()`, `network.New()`, `git.New()`, the postgres store, and pass them via `WithDisks`/`WithNetwork`/`WithGit`/`WithDatabase`. Until then a nil provider degrades to empty results and a nil store to 503.
- CORS preflight already allows `PUT` (`Access-Control-Allow-Methods: GET, POST, PUT, OPTIONS`), which `PUT /api/settings` needs.
