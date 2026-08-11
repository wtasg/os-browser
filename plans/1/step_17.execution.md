# Step 17 Execution Log: Frontend Stores

Status: **Complete** — Date: 2026-08-10

## What Was Built

All plan.md §27 global state is now represented in SolidJS stores under `src/client/stores/`, with no state library beyond `createStore`/`createSignal`. Every store is a factory (mock-friendly, per step 16's theme) plus a module-level singleton default; selectors are derived plain functions over reactive store state.

## New Files

Stores (each: `create*Store()` factory + `export const *Store = create*Store()`):
- `stores/navigation.ts` — `path` + `stack`/`forward` history, `openPath`/`goBack`/`goForward`/`canGoBack`/`canGoForward`. Duplicate opens are ignored; `goBack` moves current onto `forward`; `goForward` restores it.
- `stores/filesystem.ts` — items, `selectedPath`, `sort` (field/direction), pagination (`hasMore`/`nextCursor`), **`complete` flag** (§11/§31: when the listing was streamed, the UI must not claim global sorting), loading/error. Actions: `load(path)`, `loadMore()`, `select()`, `setSort(field)` (toggles direction), and derived `sortedItems()` (frontend-side sorting per §10).
- `stores/view.ts` — global `mode: list|tree|directory` (§8/§45) + `sidebarCollapsed` (§17).
- `stores/details.ts` — details panel `open` + `item` (§18); `toggleDetails` closes on re-selection.
- `stores/settings.ts` — `load()`/`update(partial)` via `/api/settings` + local `set`.
- `stores/recent.ts` — `load()`/`add(path, fileType)`.
- `stores/network.ts` — interfaces/connections/bluetooth/usb via one `load()` (Promise.all).
- `stores/disks.ts` — `load()`.
- `stores/search.ts` — `query`/`root`/`text`/`results`/`running`; `run()` selects filename vs text-search; `clear()`.
- `stores/preview.ts` — `path`/`mode`/`content`/`truncated`; `open(path)` loads text/markdown content via `fsRead`, leaves image/pdf to the view; `close()`.

Supporting:
- `types/index.ts` — added `ViewMode`, `SortField`, `SortDirection`, `PreviewMode`.
- `utils/path.ts` — `normalizePath` (root-relative logical paths, §33), `basename`, `dirname`.
- `utils/preview.ts` — `detectPreviewMode` (md/markdown, pdf, image set, else text) + path variant.
- `utils/config.ts` — hardened `import.meta.env` access against non-Vite contexts (enables store tests outside the browser).

## Design Decisions & WHY

1. **`complete` flag is first-class.** §31 demands the UI not pretend global sorting applies to partial/paginated data. `load` sets `complete: !has_more`; `loadMore` keeps it false until the final page. `sortedItems()` still sorts loaded rows (useful), but views can render a "partial" indicator from `state.complete`.

2. **Sorting is frontend-side (§10) and toggles on re-click.** `setSort('name')` when already `name,asc` → `name,desc`. Comparator: name via localeCompare (base sensitivity), size/modified numeric, type string.

3. **History is explicit stacks, not URL hacking.** Back/forward at the store level lets a later step bind these to browser history or keyboard shortcuts without re-architecting. Paths are normalized logical paths only (§33) — the frontend never constructs absolute filesystem paths.

4. **Factories everywhere.** `createFilesystemStore(client, pageSize)`, `createSettingsStore(client)`, etc. accept their API client, so frontend unit tests can inject a fake (same philosophy as `createApi` in step 16).

## Verification

- `npx tsc --noEmit` — passes.
- `npm run build` — passes.
- **Runtime store checks** (esbuild-bundled, run under Node): navigation open/dup-ignore/back/forward with correct stack contents; global view mode + sidebar toggle; details open/close/toggle; filesystem first-page load, `complete=false` on paginated data, name/size asc/desc sorting, cursor-append via `loadMore` → `complete=true`; path utils (`normalizePath`, `basename`, `dirname`); preview mode detection incl. case-insensitive images. **ALL PASSED** (two initial failures were wrong test expectations, not store bugs — verified against the store semantics).

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| All §27 state represented in stores | ✅ (navigation, filesystem, view, details, settings, recent, network, disks, search, preview) |
| Navigation back/forward works at store level | ✅ (verified) |
| View mode global, shared across pages | ✅ (`viewStore.state.mode`) |
| Stores expose derived selectors | ✅ (`sortedItems`, `canGoBack`, `canGoForward`) |

## Next Steps

- Step 18+ can build Sidebar/FilesView on top of `navigationStore`/`filesystemStore`/`viewStore`; preview/search/details views consume their stores directly. No raw `api.*` calls in components.
