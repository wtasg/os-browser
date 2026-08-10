# Go Backend Server (`src/server/`)

The `src/server/` directory contains the Go backend server providing REST API endpoints, real-time WebSocket event broadcasting, and read-only Linux OS integrations.

---

## Directory Architecture

```text
src/server/
├── cmd/         # Entry point package (`cmd/server/main.go`)
├── api/         # HTTP handlers, REST routing, CORS middleware, and safety enforcement
├── filesystem/  # Filesystem provider, path security boundary (`withinRoot`), & watcher
├── disk/        # System disk & partition info provider
├── network/     # Linux network interfaces, Wi-Fi, Bluetooth & USB device provider
├── git/         # Git repository detector & status provider (porcelain)
├── database/    # PostgreSQL store wrapper & automigrations
├── websocket/   # WebSocket client connection hub & hardware poller
├── config/      # Environment configuration parser (.env)
└── models/      # Backend domain structs & JSON wire responses
```

---

## Architectural Principles

1. **Provider Abstractions**: All OS subsystems (`Filesystem`, `Disk`, `Network`, `Git`, `Store`) are defined as Go interfaces in their respective packages, allowing decoupled unit testing and provider swapping.
2. **Path Boundary Security**: The `filesystem` package enforces that all path requests map strictly within `/home/$USER`. Relative path traversals (`../`) and symlink-based escapes outside the root are rejected.
3. **Strict Read-Only Operations**: All HTTP mutating methods (`POST`, `PUT`, `DELETE`, `PATCH`) on filesystem endpoints return `405 Method Not Allowed`.

---

## Detailed Subdirectory Documentation

- [cmd/README.md](cmd/README.md) — Server daemon entry point and lifecycle.
- [api/README.md](api/README.md) — REST routes, error handling, and security middleware.
- [filesystem/README.md](filesystem/README.md) — Read-only filesystem operations and security boundary.
- [disk/README.md](disk/README.md) — System disk and mount point discovery.
- [network/README.md](network/README.md) — Linux network, Wi-Fi, Bluetooth, and USB device inspection.
- [git/README.md](git/README.md) — Git repository status inspection.
- [database/README.md](database/README.md) — PostgreSQL database integration and schema migrations.
- [websocket/README.md](websocket/README.md) — WebSocket hub, connection lifecycle, and background poller.
- [config/README.md](config/README.md) — Environment configuration loading.
- [models/README.md](models/README.md) — Shared data models and wire structs.
