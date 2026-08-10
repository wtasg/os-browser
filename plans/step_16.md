# Step 16: Frontend Types and Services Layer

## Objective

Define the shared TypeScript types and the API/WebSocket service layer so UI components never issue raw REST calls (plan.md §26).

## References

- plan.md: §21 (REST API), §26 (Frontend Architecture), §28 (Server/Client Separation), §30 (Error Handling), §22 (WebSocket)

## Prerequisites

- plans/step_15.md

## Tasks

1. `types/`:
   - `FileInfo`, `DirectoryListing` (`items`, `next_cursor`, `has_more`), `SearchResult`, `GitInfo`, `Disk`, `NetworkInterface`, `NetworkConnection`, `BluetoothDevice`, `USBDevice`, `RecentFile`, `Settings`.
   - `ApiError` shaped like the backend error envelope: `{ error: { code, message, path } }`.

2. `services/api.ts`:
   - Thin typed client with `getJSON`, `postJSON`.
   - Endpoint functions: `health`, `fsRoot`, `fsList(path, pagination)`, `fsStat(path)`, `fsRead(path)`, `fsSearch(query)`, `fsTextSearch(query)`, `disks`, `networkInterfaces`, `networkConnections`, `networkBluetooth`, `networkUsb`, `gitInfo(path)`, `recentList(limit)`, `recentAdd(path, fileType)`, `settingsGet`, `settingsPut`.
   - Error handling: parse backend error envelope into `ApiError`; throw a readable error without stack traces (plan.md §30).

3. `services/websocket.ts`:
   - Connect to `VITE_WS_URL`; typed `on(type, handler)`; auto-reconnect with bounded backoff; expose `send`/`close`.
   - Event types mirror the backend (plan.md §22).

4. Mock-friendly: services accept a base URL so tests can point them anywhere.

## Acceptance Criteria

- All UI data flows through the typed service layer.
- Errors surface the backend `message` (never raw stack traces).
- WebSocket client supports typed subscription + reconnect.
