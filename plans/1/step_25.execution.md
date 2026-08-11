# Step 25 Execution Log: Disks View

Status: **Complete** — Date: 2026-08-11

## What Was Built

The Disks page (plan.md §6, §19, §45) now renders the filesystems discovered by the server as a flat table: Device, Mount Point, Filesystem, Total, Used, Available, Usage %, Read-only, Removable. It loads `GET /api/disks` on view entry and refreshes on `disk.changed` events. A disk row is only navigable when the server marks its mount with a root-relative path — i.e. the mount lies inside the `/home/$USER` boundary — so this page can never be used to escape the filesystem root. Bytes are formatted readably and usage shown as a percentage; unavailable fields render `—`.

## New/Changed Files

- `views/DisksView.tsx` — (new) the disk table: all nine columns (§6, §45), loading/error/empty states, navigable-row affordances (pointer, hover, Enter), non-navigable rows with an explanatory tooltip; loads on entry and subscribes to `disk.changed` while visible (with cleanup).
- `server/api/disks.go` — `diskNavigable` (a boolean) replaced by `diskPath` returning the canonical root-relative path for in-root mounts (`/` for the root itself, `/data` for a nested mount, `""` otherwise); `diskEntry` now carries `path`. The boundary check still runs through the validated filesystem layer (`fs.Stat`), so symlink escapes and out-of-root mounts are never navigable.
- `client/types/index.ts` — `Disk` gains `path: string` (root-relative location when navigable, `""` otherwise).
- `client/stores/disks.ts` — race-guarded `load()` (`requestId`, mirroring recent/search stores) so a stale page-entry load can't clobber a `disk.changed` reload.
- `client/App.tsx` — `disks` page renders `<DisksView />` (was a "lands in a later step" stub).
- `client/index.css` — disk table grid, sticky header, numeric alignment, navigable-row hover/focus styles.
- `server/api/providers_test.go` — `TestDisksWithInRoot` extended: root mount → `path: "/"`, nested mount → `path: "/data"`, out-of-root mount → `path: ""`.

## Design Decisions & WHY

1. **The server, not the client, decides navigability.** plan.md §4: "the frontend should never be trusted for path security; the server is the security boundary." The old API returned only an `in_root` boolean; the client would have had to derive the logical path from absolute mount points, which is exactly the kind of path math that belongs server-side. The server now returns the resolved root-relative `path` directly.
2. **Flat table, not list/tree/directory.** §45 says "the view component should be generic where practical, but do not force unrelated data into an artificial filesystem abstraction." Disks have no hierarchy, so a tree view is meaningless; a single table (the same pattern as search/recent results) is the honest rendering. The global view selector still sits in the nav bar; it simply has nothing to switch here. Note: §45's "list | tree | directory" selector requirement is only meaningfully applicable to the filesystem page and is already honored there.
3. **`disk.changed` refresh subscribes in the view, not the store.** The event client is a singleton with `on(...)` returning an unsubscribe; the view subscribes on mount (only while the page is active) and unsubscribes in `onCleanup`, so tests of the store don't need a websocket. Refreshes reload the whole list (the dataset is small; no diffing needed).
4. **Non-navigable rows still render fully** — the plan wants all disk fields visible; only the click affordance is removed, with a tooltip explaining why.

## Verification

- `go test -count=1 ./...` — all 10 packages pass (incl. the extended disks API test); `go vet ./...` clean.
- `npx tsc --noEmit`, `npm run build` — pass.
- Store-level SSR test (`/tmp/opencode/disks_store_test.mjs`) against the live backend + mock clients — pass: load returns 29 disks with all ten fields; no mounts navigable under `/home/user` on this host; error surfaces without crashing; a stale response resolving after a newer load is discarded; loading clears.
- Live headless E2E (`/tmp/opencode/disks_e2e.mjs`, Playwright chromium, real backend + Vite + a WebSocket mock installed via `addInitScript`): all columns render; 29 real rows with zero navigable; non-navigable rows carry the explanatory tooltip; a routed fake list renders; pushing a `disk.changed` event through the mocked socket triggers a fresh `/api/disks` request and re-renders the new data; with a fake in-root mount (`/data`) only that row is navigable, clicking it navigates to `Home/data`; clicking the out-of-root mount stays on the Disks page; zero page/console errors.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Disks page shows all available disk fields | ✅ |
| Navigation from a disk only works when the mount is reachable inside the home root | ✅ |
| No way to escape the filesystem boundary via this page | ✅ |
| Refreshes on `disk.changed` | ✅ |

## Next Steps

- Step 26: Network view (interfaces/Wi-Fi/Ethernet/Bluetooth/USB; the endpoints and poller events already exist — reuse the table pattern and the `network.changed` event wiring).
