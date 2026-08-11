# Step 25: Disks View

## Objective

Implement the Disks view presenting general disk/filesystem information.

## References

- plan.md: §6 (Disk Information), §19 (Disks Page), §45 (Network and Disk Views)

## Prerequisites

- plans/step_17.md (disks store), plans/step_16.md (services)

## Tasks

1. `views/DisksView.tsx`:
   - Load `GET /api/disks`; render via the global view system (list/tree/directory) where the model fits (plan.md §45).
   - Columns/fields: Device, Mount Point, Filesystem, Total, Used, Available, Usage %, Read-only, Removable (plan.md §6).
   - Format bytes readably; show usage as a simple percentage.
   - If a mount point lies within the accessible filesystem root, allow navigating into it — and only into it (plan.md §19). Navigation must never bypass the `/home/$USER` boundary.
   - Refresh when `disk.changed` events arrive (plan.md §22).
   - Unavailable fields render as empty/`—`, never invented (plan.md §16).

## Acceptance Criteria

- Disks page shows all available disk fields.
- Navigation from a disk only works when the mount is reachable inside the home root.
- No way to escape the filesystem boundary via this page.
- Refreshes on `disk.changed`.
