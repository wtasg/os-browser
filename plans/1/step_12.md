# Step 12: WebSocket Events

## Objective

Build the WebSocket event architecture so live filesystem/disk/network events can be delivered without redesigning the API.

## References

- plan.md: §22 (WebSocket), §42 (Initial Application Flow), §30 (Error Handling)

## Prerequisites

- plans/step_10.md (router wiring), plans/step_03.md (watcher concept)

## Tasks

1. Event bus in `src/server/websocket/hub.go`:
   - Simple hub: clients register/unregister; broadcast JSON events.
   - Event envelope:
     ```json
     { "type": "filesystem.changed", "path": "/home/user/project" }
     ```
   - Event types: `filesystem.changed`, `disk.changed`, `network.changed`, `usb.changed`, `bluetooth.changed`.

2. `GET /ws` handler: upgrade connection, register with the hub, keep alive with ping/pong, log connect/disconnect (plan.md §38), and close cleanly.

3. Filesystem watcher (`src/server/filesystem/watcher.go`):
   - Use a directory watcher (e.g., `fsnotify`) restricted to the filesystem root.
   - Map watcher events to `filesystem.changed` events on the hub.
   - Start/stop with the server lifecycle. Initial implementation does not need perfect real-time coverage (plan.md §22).

4. Periodic/responsive emitters for `disk.changed`, `network.changed`, `usb.changed`, `bluetooth.changed`:
   - Optional; a bounded poller or on-demand refresh is acceptable for MVP.
   - Must not break if a subsystem is unavailable.

5. Tests: hub register/broadcast/close behavior with real WebSocket connections via `httptest`.

## Acceptance Criteria

- `/ws` connects and clients receive broadcast events.
- Filesystem watcher emits `filesystem.changed` for changes inside the root.
- Event architecture is decoupled from specific providers (new watchers addable without redesign).
- Connection lifecycle is logged and errors are clean.
