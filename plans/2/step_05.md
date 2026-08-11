# Step 05: Frontend — Top Bar Revision & Global Search

## Objective

Revise the top navigation bar to the exact plan order and turn search into a persistent control in the top bar that is visible on every page. The Hidden, Settings, and Live controls get their final placement here; Hidden's filtering behavior and Settings' view are implemented in Steps 06 and 07.

## References

- plan.md: §4 (Global Search — persistent top-bar input, modes, scope), §13 (Top Content Bar Layout — exact order and Unicode controls), §31 (Top bar `data-testid`s), §41 (Accessibility), §40 (CSS flexbox), §44 (File Matrix — `NavigationBar.tsx`, `SearchBar.tsx`, `SearchView.tsx`, `stores/search.ts`)

## Prerequisites

- plans/2/step_03.md (data layer, stores, boot wiring), plans/2/step_04.md (sidebar no longer owns Search)

## Tasks

1. **Reorder `src/client/components/NavigationBar.tsx`** to the exact logical order (plan.md §13):

   ```
   Back | Forward | Breadcrumbs | Search | Hidden | List | Tree | Directory | Settings | Live
   ```

   Components/controls:
   - Back / Forward (`data-testid="nav-back"`, `data-testid="nav-forward"`) — existing history buttons.
   - Breadcrumbs — flexible space.
   - `SearchBar` (`data-testid="global-search"`) — persistent, always visible regardless of sidebar section.
   - Hidden toggle (`data-testid="hidden-toggle"`) — present now; behavior (client-side filtering) lands in Step 06. Must be an `aria-pressed` toggle.
   - View selector (`data-testid="view-list" | "view-tree" | "view-directory"`) — existing `ViewSelector` re-labeled per control.
   - Settings button (`data-testid="settings-button"`) — gear `⚙`, navigates `page = 'settings'` (view implemented in Step 07).
   - Live indicator (`data-testid="live-indicator"`) — existing `ConnectionIndicator`; green dot = connected, red = disconnected.

2. **Global search** (plan.md §4):
   - Compact persistent input + mode selector in `src/client/components/SearchBar.tsx`: `[ Search... ] [Filename ▼]`, modes Filename (default) and Text/Content.
   - Search submits against the existing backend handlers (`POST /api/filesystem/search` / `text-search` semantics; the current GET endpoints already return hidden files). Update `searchStore`/`api` only if the Step 01 wire-protocol decision migrates the endpoints to POST JSON bodies.
   - On submit, update `searchStore` and navigate the main region to `page = 'search'`.
   - `SearchView.tsx` becomes results-focused; move the search input out of the view body (it now lives in the top bar) while keeping result rendering, details-panel integration, and double-click/Enter open behavior (plan.md §4).
   - Search scope is strictly the user's exposed filesystem root (§4).

3. **Unicode controls** (plan.md §13): use `←`/`→` for history, `☷ ☷ ▦` for List/Tree/Directory, `⚙` for Settings, `●` for Live. All icon-only controls and the Live indicator need descriptive `title` and `aria-label`.

4. **Layout behavior** (plan.md §13, §40): flexbox row; Breadcrumbs and Search share the flexible space (Search may shrink); fixed navigation/action controls keep usable dimensions; the top bar must not clip or overflow at normal Ubuntu desktop widths.

5. **Test IDs** (plan.md §31): `nav-back`, `nav-forward`, `global-search`, `hidden-toggle`, `view-list`, `view-tree`, `view-directory`, `settings-button`, `live-indicator`.

6. **Search defaults integration**: honor `settings.default_search_mode` and `settings.max_search_results` from the settings store when initializing the search control and result cap (persisted from the Settings view in Step 07).

7. **Verify** — `npx tsc --noEmit` and `npm run build` pass; manual smoke: search input visible on Files/Disks/Network pages and results render in the main area.

## Acceptance Criteria

- Top bar order matches `Back | Forward | Breadcrumbs | Search | Hidden | List | Tree | Directory | Settings | Live` exactly.
- Search is visible on every page and drives the Search view from any sidebar section.
- All §31 top-bar `data-testid`s exist; all icon-only controls have `title`/`aria-label`.
- No top-bar clipping/overflow at standard desktop widths.
- `npm run build` passes.
