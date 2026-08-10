# Step 26 Execution Log: Network View

Status: **Complete** — Date: 2026-08-11

## What Was Built

The Network page (plan.md §16, §20, §45) now renders Linux network/device information in four structured sections: **Interfaces / LAN** (name, type, MAC, IPv4, IPv6, state), **Wi-Fi** (interface, SSID, connection state, signal where available — derived from wireless interfaces), **Bluetooth** (adapter, name, address, connected), and **USB** (bus, device, name, vendor). It loads `GET /api/network/interfaces`, `/connections`, `/bluetooth`, `/usb` on view entry and refreshes on `network.changed`, `usb.changed`, and `bluetooth.changed` events. Subsystems stay structured — nothing is forced into filesystem components — and missing subsystems degrade to a clean empty state rather than breaking. Unavailable fields render `—`; no values are invented. The page contains no interactive elements: it is read-only information.

## New/Changed Files

- `views/NetworkView.tsx` — (new) the four-section view: flat tables per section, loading/error/empty states, empty-section fallback text, `joinAddrs` rendering IP lists, Wi-Fi derived by filtering wireless interfaces, signal shown as dBm only when available; loads on entry and subscribes to all three change events while visible (unsubscribes in `onCleanup`).
- `server/api/network.go` — added generic `nonNil[T]` so all four handlers marshal `[]` instead of `null` when a provider returns a nil slice (the Linux provider does this for Bluetooth/USB when no adapters or devices exist). The client models every collection as an array (§16).
- `server/network/linux_provider.go` — `interfaceInfo` now initializes `IPv4`/`IPv6` as empty slices; a nil `[]string` previously marshaled to `null`, which the address columns then had to survive. The wire contract is now arrays-only.
- `client/types/index.ts` — `USBDevice` gains `vendor: string` (already emitted by the server; the USB section displays it).
- `client/stores/network.ts` — race-guarded `load()` (`requestId`, mirroring disks/recent/search) and `?? []` coercion on all four collections so a `null` payload can never break rendering.
- `client/App.tsx` — `network` page renders `<NetworkView />` (was a "lands in a later step" stub).
- `client/index.css` — network section/table grid styles, sticky headers, ellipsis overflow.
- `server/api/providers_test.go` — `TestNetworkNilSlicesMarshalEmpty`: a fake provider returning nil slices must still produce `[]` on the wire for all four endpoints.

## Design Decisions & WHY

1. **Flat structured sections, not list/tree/directory.** §45: "do not force unrelated data into an artificial filesystem abstraction." Interfaces, Wi-Fi, Bluetooth, and USB are non-hierarchical; a tree view is meaningless. The global view selector stays in the nav bar and has nothing to switch here, exactly as with the flat Disks view.
2. **Server never emits `null` for collections.** A nil Go slice marshals as `null`; the Linux provider returns nil for missing Bluetooth/USB subsystems. `nonNil` (handler-level) plus empty `IPv4`/`IPv6` slices (provider-level) make `[]` the invariant, so the client can treat every collection as an array and empty subsystems as empty arrays.
3. **Client is still defensive.** The store coerces `?? []` and `joinAddrs` tolerates `null`, so even a legacy/mock backend can't crash the view. (Found during E2E: `ipv6: null` reached `joinAddrs` and threw during render; Solid routed the synchronous throw back into the store's `catch` through `setState`, surfacing as a bogus load error. Fixing the wire contract — plus the defensive reads — removed it.)
4. **Three event subscriptions, one reload.** The poller emits `network.changed`, `usb.changed`, and `bluetooth.changed` independently (§22); any of them triggers a single `load()` fetching all four collections — the dataset is small and one round-trip keeps the view consistent.
5. **Read-only by construction.** The view has no buttons, inputs, links, or forms; it renders fetched data only (§16: "no network-modifying actions").

## Verification

- `go test -count=1 ./...` — all 10 packages pass (incl. the new `TestNetworkNilSlicesMarshalEmpty`); `go vet ./...` clean.
- `npx tsc --noEmit`, `npm run build` — pass.
- Store-level SSR test (`/tmp/opencode/network_store_test.mjs`) against the live backend + mock clients — pass: 11 interfaces, 7 connections, 4 USB devices all present with full field sets; live Bluetooth empty (no adapter) is still a real array; a `null` payload coerces to `[]`; provider failure surfaces a readable error without crashing; a stale response resolving after a newer load is discarded; loading clears.
- Live headless E2E (`/tmp/opencode/network_e2e.mjs`, Playwright chromium, real backend + Vite + a WebSocket mock driving events): four sections render; real interface rows show name/type/MAC/IPv4/IPv6/state; USB rows show bus/device/name/vendor; Wi-Fi section renders the real `wlp0s20f3` table; Bluetooth shows the clean empty state; routed fake data renders all fields in every section (MAC/IPv4/IPv6/state, SSID/state/`-45 dBm`, adapter/name/address/connected, vendor); each of `network.changed`, `usb.changed`, `bluetooth.changed` triggers a fresh `/api/network/interfaces` request and re-renders the new data; zero page/console errors.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Network page shows interfaces, Wi-Fi, Bluetooth, USB where available | ✅ |
| Missing subsystems degrade to clean empty states | ✅ |
| Global view modes apply where the model fits | ✅ (flat structured tables; selector has nothing to switch, as with Disks) |
| No network-modifying actions (read-only) | ✅ |

## Next Steps

- Steps 27+ per plan: server settings REST (largely present), client settings UI + persistence, then final integration/SSR checks. The network endpoints and poller already existed from step 17; this step was client-facing plus wire-contract hardening.
