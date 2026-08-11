# Step 11: REST API (Disks, Network, Git, Recent, Settings)

## Objective

Implement the remaining REST endpoints for disks, network, git, recent files, and settings.

## References

- plan.md: §21 (REST API), §19 (Disks Page), §20 (Network Page), §15/34 (Git), §13 (Recent Files)

## Prerequisites

- plans/step_10.md (error model, router, CORS), plans/step_06.md, step_07.md, step_08.md, step_09.md

## Tasks

1. `src/server/api/disks.go`:
   - `GET /api/disks` → `[]Disk`. Include whether the mount point is reachable within the filesystem root so the UI can enable navigation (plan.md §19). Never expose navigation outside `/home/$USER`.

2. `src/server/api/network.go`:
   - `GET /api/network/interfaces`
   - `GET /api/network/connections`
   - `GET /api/network/bluetooth`
   - `GET /api/network/usb`
   - Represent unavailable fields as null/empty (plan.md §16).

3. `src/server/api/git.go`:
   - `GET /api/git/info?path=...` → `GitInfo` or omit git info (never fail browsing).

4. `src/server/api/recent.go`:
   - `GET /api/recent?limit=...` → list recent files.
   - `POST /api/recent` `{ "path": "...", "file_type": "..." }` → upsert, return updated list or created entry. Validate the path is inside the root before recording (do not trust client).

5. `src/server/api/settings.go`:
   - `GET /api/settings` and `PUT /api/settings` backed by `user_settings`.

6. All handlers depend on the provider/store interfaces (plan.md §23, §46).

## Acceptance Criteria

- All endpoints respond with structured JSON.
- `POST /api/recent` validates paths and never records paths outside the root.
- No endpoint can modify the filesystem.
- Optional subsystems (Bluetooth, USB) return clean empty results.
