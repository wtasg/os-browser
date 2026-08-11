# Step 04: Frontend — Sidebar Redesign & Favorites View

## Objective

Redesign the sidebar into the three flex sections (User Locations, Favorites, System) and add the new `FavoritesView` main-content page. The Favorites section is independently scrollable so a large favorites list never breaks the sidebar (plan.md §3).

## References

- plan.md: §3 (Sidebar Integration), §7 (Section 1: User Locations), §8 (Section 2: Favorites), §9 (Section 3: System), §19 (Missing Favorites), §31 (Sidebar `data-testid`s), §40 (CSS flexbox), §41 (Accessibility), §44 (File Matrix — `Sidebar.tsx`, `FavoritesView.tsx`, `App.tsx`)

## Prerequisites

- plans/2/step_03.md (favorites store, `ActivePage` includes `'favorites'`)

## Tasks

1. **Redesign `src/client/components/Sidebar.tsx`** into a vertical flex column (`display: flex; flex-direction: column; height: 100%`, plan.md §9, §40):
   - **Section 1 — User Locations** (`data-testid="recent-section"`, §7):
     - Recent Files link → `page = 'recent'` (existing `RecentFilesView`).
     - Home (`~`), Documents, Downloads, Pictures, Videos → navigate to `filesystem` at the corresponding path. If a location directory does not exist on disk, disable/grey it out or hide it cleanly — never attempt to create it.
   - **Section 2 — Favorites** (`data-testid="favorites-section"`, §8):
     - `[Open Favorites]` button (`data-testid="favorites-open"`) → `page = 'favorites'`.
     - Scrollable list (`overflow-y: auto; flex: 1; min-height: 0`) of favorites from `favoritesStore`, each with a solid star icon; click navigates to the directory or opens the file preview.
     - Empty state text when there are no favorites.
   - **Section 3 — System** (`data-testid="system-section"`, §9): Disks and Network links, anchored to the bottom.
   - Preserve the existing collapsed/expand behavior and the brand header. `Search` is removed from the sidebar (moves to the top bar in Step 05).

2. **`src/client/views/FavoritesView.tsx`** (NEW):
   - Lists all favorites (sorted newest-first) in the main content area.
   - Directory favorites navigate to `filesystem`; file favorites open the preview.
   - Clicking a favorite **adds/updates the Recent Files record** (`recentStore.add`, plan.md §18) — favorites and recents stay independent: deleting a favorite never deletes its recent entry, and recents never auto-favorite.
   - Include an empty state and loading/error states.

3. **Missing favorites** (plan.md §19):
   - On render, stat each favorite path (via `fsStat`); if it no longer exists, render a **"Missing"** badge / greyed-out state in the sidebar list and the Favorites view.
   - Keep the database record; clicking a missing favorite surfaces a clear error and does not navigate.
   - Do not silently delete missing records.

4. **Routing** — `src/client/App.tsx`: add a `Match` rendering `FavoritesView` when `page === 'favorites'`.

5. **Test IDs & accessibility** (plan.md §31, §41): `sidebar`, `recent-section`, `favorites-section`, `favorites-open`, `system-section`; every interactive control gets `title` + `aria-label`.

6. **CSS** — `src/client/index.css`: flex-column sidebar with `flex: 1; min-height: 0` on the scrollable Favorites container; section headers; missing-state styling.

7. **Verify** — `npx tsc --noEmit` and `npm run build` pass.

## Acceptance Criteria

- Sidebar renders exactly three sections; Favorites list scrolls independently (`overflow-y: auto`) and never pushes the System section off the layout.
- `[Open Favorites]` opens the Favorites view; favorite clicks navigate/open correctly.
- Missing favorites show a "Missing" indicator, surface an error on click, and remain in the DB.
- Sidebar `data-testid`s from plan.md §31 are present.
- `npm run build` passes.
