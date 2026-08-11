# Step 24: Recent Files View

## Objective

Implement the Recent Files view backed by PostgreSQL recent-file records.

## References

- plan.md: §13 (Recent Files), §25 (Database), §17 (Sidebar)

## Prerequisites

- plans/step_17.md (recent store), plans/step_22.md (opening records recents)

## Tasks

1. `views/RecentFilesView.tsx`:
   - Load `GET /api/recent` on view entry; display recent files newest-first.
   - Columns: Name, Path, File type, Opened at (reuse view components where the data model fits, plan.md §45).
   - Opening a recent file from here navigates/opens it (and re-records the recent timestamp server-side, plan.md §13).
   - Empty state: "No recent files".
   - Respect the configurable limit (server truncates; UI can show "showing latest N").

2. Ensure the recent store refreshes after any open action and after events that change recents.

## Acceptance Criteria

- Recent files list renders from the database.
- Opening a file (from anywhere) moves it to the top / updates its timestamp without duplicates.
- Empty and error states are handled.
