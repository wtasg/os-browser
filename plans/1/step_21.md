# Step 21: Details Panel

## Objective

Implement the in-content details sidebar shown when an item is selected.

## References

- plan.md: §7 (Details sidebar), §18 (Main Content Layout), §43 (Initial UI)

## Prerequisites

- plans/step_19.md (selection state), plans/step_17.md (details store)

## Tasks

1. `components/DetailsPanel.tsx`:
   - Rendered inside the main content area (plan.md §18), starts closed, opens on selection, closable.
   - **Files**: Name, Path, Type, Size, Modified time, Created time if available, Git status if applicable (plan.md §7).
   - **Directories**: Name, Path, number of visible/direct children if available, Modified time if available, Git status if applicable.
   - No expensive recursive calculations (plan.md §7) — only direct children count via `fsList` (bounded) or `fsStat` metadata.
   - Fetch details via `fsStat` (+ `gitInfo` when relevant); loading/error states.
   - Format sizes (B/KB/MB/GB) and times readably via `utils/`.

2. `utils/format.ts`: `formatSize`, `formatTime`, `formatType`.

## Acceptance Criteria

- Selecting a file/dir opens the details panel with the required fields.
- The panel closes/disappears when dismissed or when selection is cleared.
- Git info shows where applicable; absent otherwise.
- Directories show child count without recursion.
