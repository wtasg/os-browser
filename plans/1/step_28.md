# Step 28: README, Verification, and Definition of Done

## Objective

Write the README, document setup/architecture/commands, and verify the full MVP against the Definition of Done.

## References

- plan.md: §40 (Development Commands), §50 (Definition of Done), §48 (MVP Definition), §49 (Agent Implementation Rules)

## Prerequisites

- All backend steps (01–14) and all frontend steps (15–27)

## Tasks

1. `README.md`:
   - Overview of `os-browser` (read-only browser for the user's filesystem).
   - Requirements (Go, Node, PostgreSQL running with `os_browser` DB/user pre-created).
   - Setup: `.env.example` → `.env`, `npm install`.
   - Commands (plan.md §40):
     ```bash
     go run ./src/server/cmd/server      # backend on :25001
     npm run dev                          # frontend on :25002
     ```
   - Architecture summary: interface-based backend layers (filesystem/disk/network/git/database), SolidJS frontend, REST + WebSocket, path-security model (root-relative paths, symlink checks).
   - Security notes: read-only guarantee, filesystem boundary, what is deliberately not implemented (plan.md §47).
   - Testing: `go test ./src/server/...`.
   - Notes that PostgreSQL DB/user must already exist (plan.md §1).

2. Full manual + automated verification against plan.md §50:
   - Backend builds; frontend builds (`tsc --noEmit`).
   - Backend starts on :25001; frontend on :25002.
   - PostgreSQL connection works; migrations run.
   - Filesystem root restricted; path traversal + symlink escapes blocked (tested).
   - Browsing, pagination, previews (txt/md modes/pdf/images), recents, git detection, disks, network, REST, WebSocket, CORS all verified.
   - No filesystem-mutation endpoint exists (checked).
   - Tests pass.
   - `git status` clean of `.env`.

## Acceptance Criteria

- README explains setup, architecture, and commands.
- Every Definition-of-Done item in plan.md §50 is verified and working.
- MVP checklist in plan.md §48 is complete.
- The project is runnable by a fresh user following the README.
