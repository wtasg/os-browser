# Step 18: App Shell and Sidebar

## Objective

Build the application shell: sidebar navigation with collapse behavior and the main content region.

## References

- plan.md: §17 (Sidebar), §18 (Main Content Layout), §43 (Initial UI)

## Prerequisites

- plans/step_17.md (stores)

## Tasks

1. `components/Sidebar.tsx`:
   - Sections: **Disks**, **Recent Files**, **Network** (plan.md §17). Clicking navigates to the corresponding view.
   - Expand/collapse button at the **top-right inside the sidebar**.
   - Expanded shows labels; collapsed shows a compact icon-only strip.
   - Minimal styling (plan.md §35) — basic layout, no visual showcase.

2. `App.tsx`:
   - Three-region layout (plan.md §18):
     - Sidebar (left).
     - Main content region: navigation bar (breadcrumbs + back/forward + view selector) on top, content area below.
     - Details sidebar rendered *inside the main content area* when an item is selected (plan.md §18, §43) — closable, initially closed.
   - Route/view switching: `filesystem | disks | network | recent | search` top-level views driven by a store.

3. `components/ViewSelector.tsx`: List | Tree | Directory toggle wired to the global view store (plan.md §45).

4. Minimal CSS: layout with borders/spacing only (plan.md §35).

## Acceptance Criteria

- Sidebar shows Disks/Recent Files/Network and collapses/expands from the top-right control.
- Main content has a navigation bar and content area; the details panel renders inside the content area and starts closed.
- Global view selector works.
- Layout is functional and unpolished-by-design.
