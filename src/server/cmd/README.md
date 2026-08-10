# Server Command Entry (`src/server/cmd/`)

This directory contains the main application entry point for the backend daemon (`src/server/cmd/server/main.go`).

---

## Initialization Lifecycle (`main.go`)

When launched, the server daemon follows a strict initialization sequence:

1. **Configuration Loading**: Parses environment variables (`.env`) via `config.LoadConfig()`.
2. **User Root Determination**: Resolves the current user's home directory (`os.UserHomeDir()`) as the effective filesystem root.
3. **Database Integration**: Connects to PostgreSQL, checks connection health, and executes schema migrations (`database.Open()`).
4. **Provider Assembly**: Instantiates Linux providers:
   - `filesystem.NewLinuxProvider(root)`
   - `disk.NewLinuxProvider()`
   - `network.NewLinuxProvider()`
   - `git.NewLinuxProvider()`
5. **WebSocket Engine**: Spawns the WebSocket hub (`websocket.NewHub()`) and background hardware poller (`websocket.NewPoller()`).
6. **Server Startup**: Configures the HTTP server and listens on port `25001`.
7. **Graceful Shutdown**: Intercepts `SIGINT` and `SIGTERM` OS signals, closing database connections, WebSocket hubs, and HTTP listeners cleanly.
