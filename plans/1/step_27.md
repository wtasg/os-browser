# Step 27: Frontend WebSocket Integration

## Objective

Wire the WebSocket client into the stores so live events refresh the UI.

## References

- plan.md: §22 (WebSocket), §42 (Initial Application Flow), §30 (Error Handling)

## Prerequisites

- plans/step_16.md (websocket service), plans/step_17.md (stores), backend step 12 (events)

## Tasks

1. On app startup:
   - Connect to the WebSocket (bounded reconnect/backoff).
   - Log/display a subtle connection state (connected / reconnecting) — plan.md §38 for the server side.

2. Event → store wiring:
   - `filesystem.changed` → refresh the current directory listing / affected directory (debounced), refresh Git badge for that path.
   - `disk.changed` → refresh disks store.
   - `network.changed`, `usb.changed`, `bluetooth.changed` → refresh respective stores.
   - Ignore unknown event types gracefully.

3. WebSocket failure must not block the app: REST still works; UI shows the app is running without live updates if disconnected (plan.md §22 — coverage need not be perfect).

## Acceptance Criteria

- Live filesystem changes refresh the visible directory.
- Disk/network/usb/bluetooth events refresh their views.
- Disconnects don't crash the app; reconnection resumes updates.
