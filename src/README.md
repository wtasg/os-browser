# Source Architecture (`src/`)

Welcome to the `os-browser` application source tree. This directory contains the entire codebase divided into two decoupled, independent sub-applications: the Go backend server (`src/server`) and the SolidJS frontend client (`src/client`).

---

## High-Level Architecture

```text
src/
├── client/          # SolidJS + TypeScript Frontend Application (:25002)
│   ├── components/  # Reusable UI widgets & viewers
│   ├── views/       # Page-level screen components
│   ├── services/    # REST API & WebSocket network clients
│   ├── stores/      # SolidJS reactive state stores
│   ├── types/       # TypeScript domain models & interfaces
│   └── utils/       # Formatting, path & rendering utilities
│
└── server/          # Go Backend REST & WebSocket Server (:25001)
    ├── cmd/         # Main application entry point (server daemon)
    ├── api/         # HTTP REST handlers, CORS, & safety enforcement
    ├── filesystem/  # Read-only filesystem provider & boundary security
    ├── disk/        # System disk & filesystem discovery provider
    ├── network/     # Linux network, Wi-Fi, Bluetooth & USB provider
    ├── git/         # Git repository & status detection provider
    ├── database/    # PostgreSQL store & schema migrations
    ├── websocket/   # Live event hub & system poller
    ├── config/      # Environment variable & configuration loader
    └── models/      # Backend domain models & wire structs
```

---

## Architectural Principles

1. **Strict Client/Server Separation**: The frontend communicates with the backend exclusively over HTTP REST endpoints and WebSocket event streams.
2. **Interface-Driven OS Providers**: Hardware, network, disk, and filesystem interactions in `src/server` are encapsulated behind clean Go interfaces, isolating Linux-specific sysfs/procfs implementations.
3. **Core Read-Only Security Boundary**: The backend strictly limits all filesystem access to `/home/$USER` and enforces read-only access (rejecting mutating verbs like `POST`, `PUT`, `DELETE` on filesystem resources).
4. **Reactive Unidirectional Data Flow**: The frontend utilizes SolidJS signals and stores to decouple component rendering from network transport.

---

## Directory Navigation Guide

- [client/README.md](client/README.md) — Comprehensive guide to the SolidJS frontend application.
- [server/README.md](server/README.md) — Comprehensive guide to the Go backend server application.
