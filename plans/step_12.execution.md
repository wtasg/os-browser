# Step 12 Execution Log: WebSocket Events

Status: **Complete** — Date: 2026-08-10

## Why This Step Exists

The REST API delivers data on demand; live events need a push channel (plan.md §22). This step builds the WebSocket event architecture — a connection hub, the `/ws` upgrade endpoint, a filesystem watcher, and periodic platform-change emitters — as a decoupled bus so new event sources can be added without redesigning the API.

## What Changed (see git log for the diff)

- `go.mod` — added `github.com/gorilla/websocket v1.5.3` and `github.com/fsnotify/fsnotify v1.9.0`.
- `src/server/models/events.go` (new) — the `Event` envelope and the five event-type constants, shared by hub, watchers, and pollers.
- `src/server/websocket/hub.go` (new) — `Hub` (register/unregister/broadcast/client-count) and slow-consumer eviction.
- `src/server/websocket/serve.go` (new) — `ServeWS` upgrade, `Client`, read/write pumps, ping/pong keepalive, origin allowlist, connect/disconnect logging (§38).
- `src/server/websocket/poller.go` (new) — change-detecting `Poller` for disk/network/usb/bluetooth.
- `src/server/filesystem/watcher.go` (new) — fsnotify watcher restricted to the root, mapping events to `filesystem.changed` with logical paths.
- `src/server/filesystem/path.go` — `withinRoot` refactored from a `LinuxFilesystem` method to a package function so the watcher reuses the exact boundary check.
- `src/server/api/server.go` — `hub` field, `WithHub`, `GET /ws` route.
- Tests: `websocket/hub_test.go`, `websocket/poller_test.go`, `filesystem/watcher_test.go`, `api/websocket_test.go`.

## The WHY Behind Each Decision

1. **The event type lives in `models`, not the websocket package.** `models.Event` is the shared envelope (§22); the hub (websocket package) broadcasts it, the watcher (filesystem package) emits it, and neither imports the other. This keeps §46's layering intact: the filesystem provider does not depend on the API/event layer, and a new event source only needs to construct a `models.Event` and call the hub's one `Broadcast` method.

2. **Hub is a trivial registry; the `Client` owns buffering.** Each client has a buffered send channel and a writer goroutine, so `Broadcast` never blocks on a slow peer. A client whose buffer is full is disconnected (evicted) rather than silently missing events or stalling the bus — honest over silent staleness. Unregister is idempotent (`delete` on a missing key), so eviction and the read pump's deferred unregister can race safely.

3. **ServeWS follows the canonical gorilla pattern with two safety additions.** Read pump sets `SetReadLimit` (512 bytes) + extends the read deadline on every pong; write pump pings every `pongWait*0.9`. Clean teardown uses a `done` channel closed once by the read pump's defer, so the write pump exits immediately on disconnect instead of leaking until the next ping tick. `conn.Close()` is safe to call from both pumps concurrently (gorilla's documented guarantee).

4. **The same origin policy as REST CORS applies to `/ws`.** `originAllowlist` accepts requests with no `Origin` header (non-browser clients) and otherwise requires the origin to be in the allowlist — the browser cross-origin boundary that protects every other endpoint is not bypassed by opening a WebSocket. The allowlist is passed in from `api.Server.allowOrigins`, so policy lives in exactly one place.

5. **The watcher emits logical paths, matching the REST API convention.** `logicalPath` converts the absolute event path to the leading-slash root-relative form (`/project`), consistent with search results. Watches are seeded by walking the root, and newly created directories are added on the fly, so coverage grows with the tree without watching anything outside the root. The `withinRoot` guard on every event is a defense-in-depth belt against events that should never have been watched.

6. **The poller is change-detecting, so clients aren't spammed.** Each tick samples the providers and broadcasts `disk.changed` / `network.changed` / `usb.changed` / `bluetooth.changed` only when `reflect.DeepEqual` detects a difference from the previous sample; the first poll runs immediately so current state is available right away. A subsystem that errors (e.g., no bluetoothctl) logs at debug and is skipped — the bus and the other subsystems keep working (acceptance criterion: optional subsystems never break it).

7. **The hub and `/ws` are optional in the API server.** `WithHub` is just another option; without it, `/ws` returns a clean 503. Assembly (step 13) is where the hub is created and shared with the watcher and poller via the `func(models.Event)` callback — the watcher emits into a callback so filesystem stays provider-pure, and wiring one closure connects everything.

8. **Tests drive real WebSocket connections through httptest.** gorilla's client dialer is used as the test client against the actual mux: two clients both receive a broadcast, disconnect unregisters, a broadcast to zero clients doesn't panic, disallowed origins get 403 while configured origins connect, and the `/ws` route works through the API server (and 503s without a hub). Watcher tests exercise top-level, newly-created-subdirectory, and post-close paths; the poller tests cover change-broadcast, dedupe, and error resilience. Three initial test failures were test-authoring bugs, not code bugs: leftover queued fsnotify events after a single `drainFor` (fixed by draining before asserting silence), and USB/Bluetooth state set before the poller's immediate first poll (fixed by changing state after the client connects).

## Verification

- `go vet ./...` — clean; `go build ./...` — pass.
- `go test ./src/server/websocket/` — 12 tests (5 hub/serve + 3 poller) pass.
- `go test ./src/server/filesystem/` — watcher tests pass (existing 27 + 3 new).
- `go test ./src/server/api/` — 2 new `/ws` route tests pass.
- Full `go test ./src/server/...` — pass; repeated `-count=3` run stable (no timing flakes).

## Notes for Next Steps

- Step 13 (assembly) should create `websocket.NewHub(logger)`, pass it via `api.WithHub`, start `filesystem.NewWatcher(root, func(ev models.Event){ hub.Broadcast(ev) }, logger)`, and run a `websocket.NewPoller(hub, disks, netProv, interval, logger)` under the server lifecycle.
- The hub does not yet support message filters (e.g., subscribe to only `filesystem.changed`); the plan doesn't require it for the MVP, and the UI can filter client-side.
- The watcher uses an immediate re-add of created directories; deeper trees are covered by the seed walk plus on-create adds, which satisfies §22's "not perfect real-time coverage".
