# Step 18 Execution Log: App Shell and Sidebar

Status: **Complete** — Date: 2026-08-10

## What Was Built

The application shell per plan.md §18/§43: sidebar (left), main region with navigation bar on top and content area below, and the details panel rendered *inside* the content area when an item is selected (closed by default).

## New/Changed Files

- `components/Sidebar.tsx` — sections Disks / Recent Files / Network (§17); expand/collapse button **at the top-right inside the sidebar**; brand "os-browser" (click returns to the filesystem page); collapsed state is a compact icon-only strip (`▤ ◷ ⌁`); active section highlighted.
- `components/ViewSelector.tsx` — List | Tree | Directory toggle wired to `viewStore.setMode` (§8, §45), `aria-pressed` active state.
- `components/Breadcrumbs.tsx` — breadcrumb trail over the current logical path (§33); each crumb navigates to its prefix; active crumb marked; "Home" root crumb.
- `components/NavigationBar.tsx` — back/forward buttons (disabled when the stack is empty) + breadcrumbs + view selector (§43).
- `components/DetailsPanel.tsx` — details aside inside the content grid (§18), showing name/path/type/size/modified with a close button; renders nothing until an item is selected.
- `App.tsx` — three-region grid: `Sidebar` | (`NavigationBar` over `content-area` + `DetailsPanel`). Top-level page switching (`filesystem | disks | network | recent | search`) driven by `viewStore.state.page`; placeholder content per page.
- `stores/view.ts` — added `page: ActivePage` + `setPage` (top-level view selection, separate from the global `mode`).
- `types/index.ts` — added `ActivePage`.
- `utils/format.ts` — `formatBytes`, `formatDate` (shared by shell and future listing views).
- `index.css` (new, imported in `main.tsx`) — minimal layout: grid regions, borders, spacing, hover/selected states, icon strip; deliberately unpolished (§35).
- Removed `components/AppHeader.tsx` / `components/AppFooter.tsx` — superseded by the shell (sidebar brand + status text); the typed API layer from step 16 remains the only backend access.

## Design Decisions & WHY

1. **`page` and `mode` are separate store fields.** `page` picks the top-level view in the content region; `mode` is the global list/tree/directory style (§8) that later applies to any listing. Keeping them apart in `viewStore` avoids a second store and matches §45 ("same view selector works across pages").

2. **Brand click returns to filesystem.** §17's sidebar lists only Disks/Recent/Network, but the user needs a way back to the file browser; the brand acts as the "Home" affordance, and the breadcrumb root already gives "Home" too.

3. **Collapse is layout-only CSS.** The collapsed sidebar hides `.nav-label` and centers icons (`.sidebar-collapsed .nav-label { display: none }`); no JS re-render needed beyond the `sidebarCollapsed` class. The control stays visible in both states, per §17's diagram.

4. **Details panel lives in the content grid column, not a second browser-level sidebar** (§18 explicitly requires this). `.content` is `grid-template-columns: 1fr auto`; when nothing is selected `DetailsPanel` renders `null` and the content area takes the full width.

5. **Back/forward are disabled, not hidden, at the root** — clear affordance with `:disabled` styling; wired to `navigationStore.canGoBack/canGoForward`.

## Verification

- `npx tsc --noEmit` — passes; `npm run build` — passes (CSS now emitted, 2.76 kB).
- Headless-Chrome render of the live dev server confirms the exact §43 structure: sidebar with brand + top-right `‹` + Disks/Recent/Network, nav-bar with Back/Forward (disabled at root), "Home" breadcrumb active, List active in the view selector, and **no details panel in the DOM** (closed by default; the only `details-panel` match was in the inlined stylesheet).
- Store behaviors (toggleSidebar, setMode, and now setPage) are the same trivial store operations already verified in step 17.

## Acceptance Criteria

| Criterion | Result |
| :--- | :---: |
| Sidebar shows Disks/Recent Files/Network; collapses/expands from top-right control | ✅ |
| Main content has nav bar + content area; details panel inside content, starts closed | ✅ |
| Global view selector works | ✅ (wired to `viewStore`) |
| Layout functional, unpolished by design | ✅ (§35) |

## Next Steps

- Step 19+ builds the FilesView (list/tree/directory renderers over `filesystemStore`), which will populate the content area and open the details panel via `detailsStore`.
