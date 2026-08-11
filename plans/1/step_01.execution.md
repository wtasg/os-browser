# Step 01 Execution Log

Status: **Complete** — Date: 2026-08-10

## Objective

Repository scaffolding for `os-browser`: base directory layout, Go backend module, SolidJS/Vite frontend config, environment files, and placeholder README.

## Environment

- Go 1.26.1 (linux/amd64)
- Node v24.18.0, npm 12.0.1
- Working dir: `/home/user/src/gh/wtasg/os-browser`

## Files Created

| Path | Purpose |
| --- | --- |
| `go.mod` | Go module `github.com/wtasg/os-browser`, go 1.26 |
| `src/server/cmd/server/main.go` | Minimal server stub |
| `package.json` | npm scripts (`dev`, `build`, `preview`, `typecheck`) |
| `tsconfig.json` | TS strict config, `jsxImportSource: solid-js`, `moduleResolution: bundler` |
| `vite.config.ts` | Vite root `src/client`, host/port from `CLIENT_HOST`/`CLIENT_PORT`, default 127.0.0.1:25002 |
| `src/client/index.html` | Vite entry HTML |
| `src/client/main.tsx` | SolidJS mount |
| `src/client/App.tsx` | Placeholder app |
| `.env.example` | Env vars per plan.md §37/§1 |
| `.gitignore` | Updated (`.env`, `node_modules/`, `dist/`, build artifacts) |
| `README.md` | Placeholder with setup/dev/test commands |

Directories created:

```text
src/client/{components,views,services,stores,types,utils}
src/server/{cmd/server,api,filesystem,network,disk,git,database,config,models,websocket}
migrations/ scripts/
```

## Commands Used

```bash
# 1. Create directory layout
mkdir -p src/client/{components,views,services,stores,types,utils} \
         src/server/{cmd/server,api,filesystem,network,disk,git,database,config,models,websocket} \
         migrations scripts

# 2. Backend scaffold
go mod init  # (module written directly: github.com/wtasg/os-browser)
go build -o server.exe ./src/server/cmd/server   # verify stub compiles -> OK

# 3. Frontend deps
npm install solid-js                     # solid-js ^1.9.14
npm install -D vite @vitejs/plugin-solid typescript @types/node   # FAILED: @vitejs/plugin-solid -> 404

# 4. Verify correct package name on registry
npm view vite-plugin-solid version       # 2.11.14  (correct plugin)
npm view vite version                    # 8.2.1
npm view typescript version              # 7.0.2

# 5. Reinstall with correct plugin
npm install -D vite vite-plugin-solid typescript @types/node      # OK
# Installed: vite ^8.2.1, vite-plugin-solid ^2.11.14, typescript ^7.0.2, @types/node ^26.2.0

# 6. Typecheck + production build
npx tsc --noEmit    # OK
npm run build       # OK -> dist/index.html + assets

# 7. Dev server verification
npm run dev         # Vite ready on http://127.0.0.1:25002/
curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:25002/     # 200
curl -s http://127.0.0.1:25002/main.tsx                            # solid JSX transform works
curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:25002/App.tsx  # 200

# 8. Verify .env ignore rules
printf 'TEST=1\n' > .env
git check-ignore -v .env node_modules dist   # all ignored
rm .env                                       # removed again (must not be committed)

# 9. Binary artifact handling
go build -o server.exe ./src/server/cmd/server   # binary named server.exe on all platforms
file server.exe   # ELF 64-bit Go executable (Linux ignores extensions)
rm -f server.exe  # build artifact, git-ignored via *.exe

# NOTE: `go build ./...` (no -o) writes the main-package executable as `server`
# in the current directory. Do NOT ignore it with a bare `server` pattern.
# See plans/step_02.md (Addendum).
```

## Issues Encountered

1. **Wrong plugin name**: `@vitejs/plugin-solid` does not exist on npm (404). The correct package is `vite-plugin-solid` (v2.11.14). Verified via `npm view` before reinstalling.
2. **Compiled binary in repo root**: `go build ./...` (no `-o`) writes the main-package executable as `server` in the current directory. Removed it and standardized the build on `go build -o server.exe ./src/server/cmd/server`, with `*.exe` (plus anchored `/bin/server.exe` and `/src/server/cmd/server/server.exe`) in `.gitignore`.
3. **Unanchored gitignore trap (critical)**: an early `.gitignore` entry `server` matched *every* file or directory named `server` at any depth, so the entire `src/server/` source tree became silently git-ignored (the backend config code written in step 02 did not show up in `git status`). Fixed by removing the bare `server` pattern and switching binary builds to the `.exe` suffix. Full analysis in `plans/step_02.md` (Addendum).
4. **`pkill -f vite` self-kill**: a `pkill -f` pattern containing "vite" matched the invoking shell command itself and hung the session. Resolved by using targeted `pgrep` inspection instead. (Vite dev server was confirmed stopped.)
5. `.gitignore` already contained `plan.md`; preserved it and appended new ignore rules.

## Verification Results

- `go build -o server.exe ./src/server/cmd/server` — passes (binary `server.exe`, runs, exit 0)
- `go vet ./...` — passes
- `npx tsc --noEmit` — passes
- `npm run build` — passes (dist output generated)
- `npm run dev` — serves 200 on http://127.0.0.1:25002/, Solid JSX transforms correctly
- `.env` — git-ignored, not present in repo
- `server.exe` — git-ignored; `src/server/` is NOT ignored (verified via `git status`)
- `git status --short` — shows only intended files (no `.env`, no `server.exe`, no `dist/`)

## Notes for Next Steps

- `vite.config.ts` reads `CLIENT_HOST`/`CLIENT_PORT` from the environment with 25002 default; step 15 will add `VITE_API_URL` / `VITE_WS_URL` configurable base URLs.
- The `server.exe` binary and `dist/` are build artifacts and are intentionally not committed. The backend source tree lives under `src/server/` and is always tracked.
- Frontend deps recorded: solid-js ^1.9.14, vite ^8.2.1, vite-plugin-solid ^2.11.14, typescript ^7.0.2, @types/node ^26.2.0.
