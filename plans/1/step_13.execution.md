# Step 13 Execution Log: Server Assembly and Startup

Status: **Complete** — Date: 2026-08-10

## What Was Built

Assembled the long-latent server stub into a real startup sequence per plan.md §42, and brought the health endpoint in line with §41.

### Changed Files
- `src/server/cmd/server/main.go` — replaced the stub `main()` with the full wiring: config → DB → filesystem → providers → event system → HTTP server + graceful shutdown.
- `src/server/cmd/server/main_test.go` — new `TestClientOrigins`.
- `src/server/api/server.go` — `handleHealth` now reports `"filesystem":"ok"` alongside the existing optional `"database"` field (§41).

## Design Decisions & WHY

1. **Logger is set up before config loading.** `config.Load()` logs configuration (host/port/name, never the password, per §38). Setting the text handler + `slog.SetDefault` first means that config log lands in the same format as everything else, and startup errors have a handler already installed.

2. **Strict startup ordering (§42 steps 1–10).** DB connect+migrate before filesystem so a migration failure aborts early; filesystem before providers (watchers need the root); all infrastructure before the API server so `api.NewServer` receives live dependencies. Each failure returns a wrapped, logged error and a non-zero exit — startup is fail-fast, but operational subsystems are not (see #4).

3. **`run()` returns error, `main()` maps to exit code.** `main` is 5 lines: run, log, exit. This keeps the exit path single-pointed and testable (`run` is a plain function).

4. **The filesystem watcher degrades gracefully, not fatally.** Initial implementation hit a real environment limit: `/proc/sys/fs/inotify/max_user_instances` was exhausted (128), so `fsnotify.NewWatcher` returned `ENOSPC`. A fatal path would brick the whole server in constrained environments (containers, shared CI). Since the change-pollers still emit events (30s granularity) and the plan explicitly treats optional subsystems as non-fatal (§41's spirit: "do not fail because an optional subsystem is unavailable"), a watcher-init failure now logs a WARN and continues polling-only. The watcher's own `filesystem` tests still cover the happy path.

5. **CORS origins are derived from config (§28), with a loopback mirror.** `clientOrigins` emits `http://127.0.0.1:25002` from the configured client address, plus `http://localhost:25002` when the host is loopback — because users type `localhost` in the browser while Vite binds `127.0.0.1`. Verified live: an `OPTIONS` preflight from `http://localhost:25002` returns the correct `Access-Control-Allow-Origin` + methods + headers, 204.

6. **Recent files stay bounded (§13 "limit recent entries").** The store's `PruneRecent` was previously dead code. `startRecentPrune` runs it immediately at boot (so an oversized existing table is trimmed now, not in an hour) and then on a 1h schedule, each run with its own 30s timeout so a slow DB can't stall the loop. The returned stop func cancels and joins the goroutine. Failures are logged, never fatal.

7. **Explicit HTTP server hardening.** `ReadHeaderTimeout: 10s` (slowloris guard), `Read/WriteTimeout: 30s`, `IdleTimeout: 120s`; `net.Listen` before `Serve` so a port conflict is a clean startup error rather than an async failure. WebSocket connections are governed by the API server's own read-limit option from step 10 (default 1 MiB).

8. **Graceful shutdown with ordered teardown.** `signal.Notify(SIGINT, SIGTERM)` → `httpServer.Shutdown` with a 10s budget (drains in-flight requests) → deferred LIFO cleanup: poller cancel, prune stop, watcher close, DB pool close. Verified live: `kill -INT` → "shutdown signal received" → "server stopped", process exits cleanly.

9. **Degraded-mode verification was deliberate.** Rather than papering over the inotify failure, the log explicitly shows `level=WARN ... "filesystem watcher unavailable, falling back to polling only" error="no space left on device"` and the server still serves health/root/CORS. The next run on a machine with free inotify instances gets real-time events automatically.

## Live Verification (real .env + postgres container)

- `GET /api/health` → `{"database":"ok","filesystem":"ok","status":"ok"}`
- `GET /api/filesystem/root` → `{"absolute_root":"/home/user","root":"/"}`
- `OPTIONS /api/recent` from `Origin: http://localhost:25002` → 204 with `Access-Control-Allow-Origin: http://localhost:25002`, `Access-Control-Allow-Methods: GET, POST, PUT, OPTIONS`, `Access-Control-Allow-Headers: Content-Type`
- SIGINT → graceful stop, exit 0
- Full `go vet ./src/server/...` + `go test ./src/server/...` green; gofmt clean

## Next Steps

- Step 14 (frontend scaffolding) can now target a fully wired backend on `http://127.0.0.1:25001`.
- If real-time events are wanted in this environment, raise `/proc/sys/fs/inotify/max_user_instances` (or document the poller fallback — which is what the log now does).
