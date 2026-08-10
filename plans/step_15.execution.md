# Step 15 Execution Log: Frontend Scaffolding

Status: **Complete** — Date: 2026-08-10

## What Was Built

The step-01 scaffold (package.json, vite.config.ts, tsconfig.json, index.html, `main.tsx`) already existed with a counter-demo `App.tsx`. Step 15 replaced the demo with the real placeholder shell, introduced the configurable API/WebSocket base URLs (§28), and seeded the client architecture layers (§26) so later steps never scatter REST calls through components.

## Changed Files

- `src/client/utils/config.ts` (new) — the single source of backend origins:
  - `API_BASE_URL` from `import.meta.env.VITE_API_URL`, default `http://localhost:25001`.
  - `WS_URL` from `import.meta.env.VITE_WS_URL`, default derived from the API URL (`http`→`ws` + `/ws`) → `ws://localhost:25001/ws`.
  - Trailing slashes normalized; empty env values fall back to defaults.
- `src/client/types/index.ts` (new) — TypeScript mirrors of the backend JSON contract: `FileInfo`, `DirectoryListing`, `SearchResult`, `RootInfo`, `Disk`, `NetworkInterface`/`Connection`, `BluetoothDevice`, `USBDevice`, `RecentFile`, `EventMessage`, `ErrorBody`/`ErrorResponse`, `HealthResponse`.
- `src/client/services/api.ts` (new) — the API layer (§26: no REST calls in components):
  - `ApiError` parses the backend's unified `{error:{code,message,path}}` body so views get structured failures.
  - `request<T>` builds the URL from `API_BASE_URL` and throws `ApiError` on non-2xx.
  - Typed functions for every endpoint: health, root, list (page_size/cursor), stat, read, search, text-search, disks, network interfaces/connections, bluetooth, usb, git info, recent list + add.
- `src/client/services/websocket.ts` (new) — minimal `connectEvents` wiring `WS_URL` (expanded in the WebSocket step).
- `src/client/components/AppHeader.tsx`, `src/client/components/AppFooter.tsx` (new) — placeholder header/footer regions.
- `src/client/App.tsx` — shell layout: `<AppHeader/>` / `<main/>` / `<AppFooter/>`.
- `.env.example` — documented `VITE_API_URL` / `VITE_WS_URL`; `.env` — added the two dev values (harmless to the Go server, which ignores `VITE_*`).

## Design Decisions & WHY

1. **Origins live in exactly one module.** `utils/config.ts` is imported by `services/api.ts` and `services/websocket.ts`; no component knows the backend origin. This satisfies §28's "no hard-coded backend origin scattered through components" and makes the CORS origin (server side, step 13) and the frontend origin (client side) agree by construction.

2. **WS URL derives from the API URL when not overridden.** Keeps default parity with the backend (`25001`), while still allowing an independent `VITE_WS_URL` for reverse-proxy setups.

3. **Typed API layer established the pattern early.** `api.ts` is intentionally the *only* module that calls `fetch`. Every later view/store consumes typed functions; when an endpoint changes shape, the compiler flags the call sites.

4. **`ApiError` carries `code`/`path`.** The backend's error contract (§44) is preserved client-side, so a future error UI can branch on `error.code` (`invalid_path`, `not_found`, …) instead of status numbers.

5. **Env vars documented in `.env.example`.** The Go config (`config.Load`) already reads `.env`; adding `VITE_*` keys there makes the frontend overrides discoverable without new config machinery.

## Verification

- `npx tsc --noEmit` — passes (strict mode, `noUnusedLocals`/`noUnusedParameters`).
- `npm run build` — `tsc --noEmit && vite build` succeeds; dist bundle built (10.48 kB js).
- `npm run dev` — serves `http://127.0.0.1:25002/` (CLIENT_HOST/CLIENT_PORT), HTTP 200.
- On-demand module transforms all 200 (App.tsx, config.ts, api.ts); no errors/failed lines in the Vite log.
- Defaults verified by code: `API_BASE_URL === "http://localhost:25001"`, `WS_URL === "ws://localhost:25001/ws"` when env unset.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| `npm run dev` serves on `http://localhost:25002` | ✅ (binds `127.0.0.1:25002`, serves 200) |
| `npx tsc --noEmit` passes | ✅ |
| Base URL configuration exists for API and WebSocket | ✅ (`utils/config.ts`) |

## Next Steps

- Step 16+ can build the FilesView/Sidebar on top of `api.list()`/`api.stat()` and `connectEvents()`; the type surface and URL resolution are already in place.
