# Step 23: Search UI

## Objective

Add filename/path search and text search to the UI.

## References

- plan.md: §12 (File Search), §31 (Streaming), §26 (Frontend Architecture)

## Prerequisites

- plans/step_19.md, plans/step_17.md (search store), plans/step_16.md (services)

## Tasks

1. `components/SearchBar.tsx`:
   - Input for filename/path search (find-like) and separate input/toggle for text search (grep-like).
   - Search within the exposed home root by default; scope to current directory when appropriate.
   - Debounced or submit-triggered calls to `fsSearch` / `fsTextSearch`.

2. `views/SearchView.tsx` (or results inline):
   - Filename results: rows of Path, Name, Type, Size, Modified (plan.md §12); click navigates to the containing directory; Enter/double-click opens.
   - Text search results: `path:line` list (plan.md §12); clicking opens the file (and jumps to line if supported by the viewer).
   - Results may be streamed/paginated — reflect partial state, no global-sort claim (plan.md §31).
   - Clear error display; search failures never crash the app (plan.md §30).

3. Respect backend bounds: show truncation notice when results/files are capped.

## Acceptance Criteria

- Filename and text search both work from the UI.
- Results are navigable (open files, go to containing directory).
- Search state (running, error, has_more) is reflected in the UI.
