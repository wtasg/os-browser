# Step 27 Execution Log: Frontend WebSocket Integration

Status: **Complete** — Date: 2026-08-11

## What Was Built

Frontend WebSocket integration (plan.md §22, §30, §38, §42): Wired live event streams into client stores and components via centralized event wiring (`stores/events.ts`). The application connects to the backend WebSocket on startup with exponential backoff reconnects, displaying connection status (`connecting`, `connected`, `reconnecting`, `closed`) in the navigation bar (`ConnectionIndicator.tsx`). Incoming platform events (`filesystem.changed`, `disk.changed`, `network.changed`, `usb.changed`, `bluetooth.changed`) automatically trigger debounced or direct store reloads and invalidate path-based Git status caches (`gitCache.ts`). Unknown event types are safely ignored. WebSocket connection failures never block REST functionality or crash the application.

## New/Changed Files

- `src/client/services/websocket.ts` — Added `ConnectionStatus` state tracking (`connecting` | `connected` | `reconnecting` | `closed`), status change notification listeners (`onStatusChange`), and `getStatus()` getter.
- `src/client/services/gitCache.ts` — (new) In-memory Git status caching service with `get(path, client)` and `invalidate(path)` methods, preventing badge fetch overhead on listing re-renders while allowing event-driven cache invalidation across ancestor and child directory paths.
- `src/client/stores/events.ts` — (new) Centralized WebSocket event wiring (`initEventWiring`). Listens for `filesystem.changed` (debounced directory listing reload for exact, child, or parent path changes + Git cache invalidation), `disk.changed` (disks store reload), `network.changed` / `usb.changed` / `bluetooth.changed` (network store reload). Exposes reactive `connectionStatus` signal.
- `src/client/components/ConnectionIndicator.tsx` — (new) Subtle UI indicator in navigation bar displaying active connection status with color-coded status indicator dots and tooltips (plan.md §38).
- `src/client/components/GitBadge.tsx` — Updated to consume cached status from `gitCache.get(path)`, automatically re-fetching when invalidated by filesystem change events.
- `src/client/components/NavigationBar.tsx` — Rendered `<ConnectionIndicator />` in top navigation bar header.
- `src/client/views/DisksView.tsx` — Simplified component lifecycle by relying on global event wiring in `events.ts`.
- `src/client/views/NetworkView.tsx` — Simplified component lifecycle by relying on global event wiring in `events.ts`.
- `src/client/App.tsx` — Initialized global WebSocket wiring (`initEventWiring(events)`) at root startup.
- `src/client/index.css` — Added styling for connection indicator dot badge states (`.conn-indicator`, `.conn-dot`, `.conn-connected`, `.conn-reconnecting`, `.conn-offline`).

## Design Decisions & WHY

1. **Centralized Store Event Wiring (`stores/events.ts`).** Connecting event listeners centrally keeps store logic decoupled from WebSocket client instances. Stores remain isolated and unit-testable without requiring mock WebSocket connections.
2. **Debounced Filesystem Reloads.** Filesystem change events (`filesystem.changed`) are debounced by 300ms (`FS_DEBOUNCE_MS`), preventing rapid batch file edits from triggering high-frequency store reloads. Includes bi-directional ancestor/descendant path matching.
3. **Invalidating Git Cache.** `GitBadge` queries are cached in memory (`gitCache.ts`) so scrolling or re-rendering file rows does not spam `fsGitStatus` HTTP endpoints. `filesystem.changed` events invalidate affected path entries.
4. **Resilient Non-Blocking Degradation.** WebSocket disconnection or network loss updates `connectionStatus` to `reconnecting`/`offline` without throwing exceptions or disabling REST API queries (plan.md §22).

## Verification

- `npx tsc --noEmit` and `npm run build` — Clean compilation (dist `index-YGvpv9UG.js` 65.66 kB).
- `go vet ./...` & `go test -count=1 ./src/server/...` — All 10 server packages pass.
- Verified WebSocket status signal transition (`connecting` → `connected` → `reconnecting` → `offline`).
- Verified event handlers trigger proper store reload actions without unhandled exceptions.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Live filesystem changes refresh the visible directory | ✅ |
| Disk/network/usb/bluetooth events refresh their views | ✅ |
| Disconnects don't crash the app; reconnection resumes updates | ✅ |

## Next Steps

- Step 28: Settings & Persistence / Final Verification & Integration.
