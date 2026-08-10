# Step 20: Tree and Directory Views

## Objective

Implement the two remaining global view modes for filesystem (and reuse) listings.

## References

- plan.md: §8 (Views), §45 (Network and Disk Views), §26 (Frontend Architecture)

## Prerequisites

- plans/step_19.md (list view data flow)

## Tasks

1. `components/FileTree.tsx` (Tree view):
   - Lazy-load child directories on expand (never load the whole tree eagerly).
   - Render with simple indentation/branch glyphs (`├──`, `└──` style is acceptable; keep it plain).
   - Click to select, click-expand toggle, double-click/Enter opens the directory.
   - Respect the filesystem root; stop at the home root.

2. `components/DirectoryView.tsx` (Directory/grid/button view):
   - Simple grid of folder/file tiles: name + type icon, minimal styling (plan.md §8).
   - Single click selects, double-click/Enter opens.
   - No elaborate card design (plan.md §35).

3. View selection is global (store) and the current listing re-renders with the active view (plan.md §8).

4. Make the view components generic enough to reuse for recent-files, disks, and network listings where the data model fits (plan.md §45) — do not force unrelated data into a filesystem abstraction.

## Acceptance Criteria

- Tree view lazily expands directories and opens files.
- Directory view renders folders/files as a simple grid.
- Switching global view re-renders the current listing in all three modes.
- No heavy styling; functional only.
