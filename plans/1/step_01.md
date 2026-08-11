# Step 01: Repository Scaffolding

## Objective

Create the base repository structure, build configuration, and environment files so both the Go backend and the SolidJS frontend can be created incrementally in later steps.

## References

- plan.md: §1 (Technology Stack), §2 (Repository Structure), §37 (Configuration), §38 (Logging), §40 (Development Commands)

## Prerequisites

- None. This is the first step.

## Tasks

1. Create the directory layout:

   ```
   src/client/
   src/server/cmd/server/
   src/server/api/
   src/server/filesystem/
   src/server/network/
   src/server/disk/
   src/server/git/
   src/server/database/
   src/server/config/
   src/server/models/
   src/server/websocket/
   migrations/
   scripts/
   plans/
   ```

2. Backend:
   - `go.mod` for the server module. Keep standard-library dependencies where possible.
   - Place the server entrypoint at `src/server/cmd/server/main.go` (may be a minimal stub for now).

3. Frontend:
   - `package.json` with SolidJS + TypeScript + Vite.
   - `tsconfig.json`.
   - `vite.config.ts` configured to serve on `CLIENT_HOST:CLIENT_PORT` (25002).

4. Environment:
   - Create `.env.example` with the variables from plan.md §37 and §1:

     ```
     DATABASE_HOST=localhost
     DATABASE_PORT=5432
     DATABASE_NAME=os_browser
     DATABASE_USER=osbrowser1user
     DATABASE_PASSWORD=osbrowser1password

     SERVER_HOST=127.0.0.1
     SERVER_PORT=25001

     CLIENT_HOST=127.0.0.1
     CLIENT_PORT=25002

     FILESYSTEM_ROOT=
     ```

   - `.gitignore` must exclude `.env` (verify it is not committed).

5. Placeholder README (expanded in a later step).

## Acceptance Criteria

- `os-browser/src/client` and `os-browser/src/server` exist.
- `go.mod` is valid (`go build -o server.exe ./src/server/cmd/server` succeeds on the stub; the binary is named with a `.exe` suffix even on Linux so it never collides with the `src/server/` source tree).
- `npm install` succeeds and `npm run dev` starts Vite on 25002 (a default placeholder page is fine).
- `.env.example` matches the plan's variables; `.env` is git-ignored and not present.
