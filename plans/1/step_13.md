# Step 13: Server Assembly and Startup

## Objective

Wire all providers, handlers, and the event system into the server binary with a correct startup sequence and structured logging.

## References

- plan.md: §42 (Initial Application Flow), §23 (Backend Architecture), §38 (Logging), §40 (Development Commands)

## Prerequisites

- All backend steps: 02–12

## Tasks

1. `src/server/cmd/server/main.go`:
   - Load config (step 02).
   - Determine home directory and validate the filesystem root (step 03).
   - Connect to PostgreSQL and run migrations (step 09). Bounded retry; exit with a clear error if DB unreachable.
   - Initialize filesystem, disk, network, git providers (steps 03, 06, 07, 08).
   - Initialize WebSocket hub + watchers (step 12).
   - Construct `api.Server` with interface dependencies (plan.md §23):
     ```go
     type Server struct {
         filesystem filesystem.Filesystem
         disks      disk.Provider
         network    network.Provider
         git        git.Provider
         database   database.Store
     }
     ```
   - Register routes with CORS for the frontend origin (steps 10–11).
   - Start HTTP server on `SERVER_HOST:SERVER_PORT` (25001).
   - Graceful shutdown on SIGINT/SIGTERM (stop watchers, close hub, close DB).

2. Structured logging (log/slog):
   - Startup, config errors, HTTP errors, WebSocket connect/disconnect, filesystem/search/database errors.
   - Never log file contents, database passwords, or credentials (plan.md §38).

3. `GET /api/health` returns `{"status":"ok"}` with optional `database`/`filesystem` fields (plan.md §41).

## Acceptance Criteria

- `go run ./src/server/cmd/server` starts on `http://localhost:25001` with `.env` config.
- Health endpoint responds `{"status":"ok"}`.
- All providers initialize; optional subsystems degrade gracefully.
- Graceful shutdown works without hanging.
- No filesystem mutation capability exists anywhere in the binary.
