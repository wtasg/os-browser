# Frontend Services (`src/client/services/`)

This directory contains low-level network transport clients and data caching services.

---

## Module Specifications

- **`api.ts`**: Unified typed HTTP REST client wrappers (`fsList`, `fsStat`, `fsRead`, `fsSearch`, `fsTextSearch`, `disksList`, `networkInterfaces`, `gitStatus`, `recentList`, `recentAdd`, `settingsGet`, `settingsPut` via `putJSON`, `favoritesList`/`favoritesAdd`/`favoritesDelete`, etc.). Converts path boundaries via `wirePath`, keeps favorites on the `~/` application path form, and parses backend JSON error payloads into structured `ApiError` instances.
- **`websocket.ts`**: WebSocket event client (`createEventClient`). Establishes a persistent connection to `ws://.../ws` with exponential backoff reconnection (`MIN_DELAY = 500ms`, `MAX_DELAY = 8000ms`), dispatches typed event messages, and maintains a reactive `ConnectionStatus` signal.
- **`gitCache.ts`**: In-memory caching service for directory Git status (`GitInfo`). Caches branch/dirty status per directory path to prevent duplicate HTTP requests during listing renders, and provides multi-level path invalidation (`invalidate(path)`) triggered by filesystem WebSocket change events.
