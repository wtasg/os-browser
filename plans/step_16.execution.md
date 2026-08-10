# Step 16 Execution Log: Frontend Types and Services Layer

Status: **Complete** — Date: 2026-08-10

## What Was Built

Step 15 seeded the types and a first-pass API client; step 16 formalized them into the §26 service layer and added what the acceptance criteria demand: `Settings` type + settings endpoints, named `getJSON`/`postJSON`, a typed WebSocket client with reconnection, mock-friendly base-URL injection, and a concrete demonstration that all UI data flows through the typed layer.

## Changed Files

- `src/client/types/index.ts` — added `Settings = Record<string, unknown>` (flat key→value persisted object). Error envelope types (`ErrorBody`, `ErrorResponse`) already present from step 15.
- `src/client/services/api.ts` — rewritten:
  - `createApi(baseUrl)` factory → a fully typed `ApiClient` (16 endpoint functions + `getJSON`/`postJSON`), so tests can point the client at any backend without touching component code (task 4).
  - Endpoint names now match step 16 exactly: `health`, `fsRoot`, `fsList`, `fsStat`, `fsRead`, `fsSearch`, `fsTextSearch`, `disks`, `networkInterfaces`, `networkConnections`, `networkBluetooth`, `networkUsb`, `gitInfo`, `recentList`, `recentAdd`, `settingsGet`, `settingsPut` (the last two are new).
  - `ApiError` — parses the backend envelope into `code`/`message`/`path`/`status`, and **overrides the `stack` getter to return the message**, so surfaced text is always the readable backend message, never an internal trace (plan.md §30).
  - Default `export const api = createApi(API_BASE_URL)` bound to the §28 origin.
- `src/client/services/websocket.ts` — rewritten:
  - `createEventClient(baseUrl)` with typed `on(type, handler)` returning an unsubscribe fn; `send(payload)` (forward-looking — the backend currently consumes only pings, `serve.go`); `close()`.
  - Auto-reconnect with bounded exponential backoff: 500ms → 8000ms cap, reset to 500ms on open, no reconnect after `close()`.
  - Event types mirror `models/events.go`: `filesystem.changed`, `disk.changed`, `network.changed`, `usb.changed`, `bluetooth.changed`.
  - Default `export const events = createEventClient(WS_URL)`.
- `src/client/components/AppFooter.tsx` — footer now calls `api.health()` on mount and renders `connected (backend:ok · backend:ok)` or `unreachable (message)`. This is the proof point that UI data flows only through the typed layer.

## Design Decisions & WHY

1. **Factory + injected base URL (task 4).** `createApi`/`createEventClient` take the origin as an argument; the module-level defaults are just instances. Future frontend tests can spin up an httptest server and construct `createApi(ts.URL)` — zero coupling to the Vite env.

2. **Stack suppression via a getter, not `delete`.** `override get stack()` keeps `err.message` as the single surfaced string; `ApiError` still *is* an `Error` for `instanceof` handling. Satisfies §30 "display useful errors without exposing internal stack traces."

3. **Reconnect is self-contained.** `close()` flips a `closed` flag and clears the timer so neither the error handler nor the close handler can schedule a reconnect after teardown. Backoff state resets on a successful `open` so flapping connections don't stay slow forever.

4. **Every endpoint typed.** `fsList` carries `Pagination` (`pageSize`, `cursor`), searches carry `query`/`root`/`maxResults`. A backend shape change fails at compile time at every call site.

## Verification

- `npx tsc --noEmit` — passes.
- `npm run build` — passes (13.29 kB js).
- **Live end-to-end** (real Go backend + Vite dev + headless Chrome):
  - Dev server serves 200 on `:25002`; `AppFooter.tsx`/`api.ts` transform 200.
  - Rendered DOM: header shows `ws://localhost:25001/ws` (config resolution), footer shows `connected (backend:ok · backend:ok)` — the typed `api.health()` reached the live backend through `createApi` and displayed the backend envelope.
- No errors in Vite or backend logs during the run.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| All UI data flows through the typed service layer | ✅ (footer health via `api.health()`) |
| Errors surface the backend `message` (never stack traces) | ✅ (`ApiError.stack` → message) |
| WebSocket client supports typed subscription + reconnect | ✅ (`on(type, handler)`, bounded backoff, `send`/`close`) |
| Services mock-friendly via injected base URL | ✅ (`createApi`/`createEventClient`) |

## Next Steps

- Step 17+ (filesystem view) consumes `api.fsList`/`fsStat`/`fsRead` and `events.on('filesystem.changed', …)` with the types already in place.
