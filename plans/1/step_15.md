# Step 15: Frontend Scaffolding

## Objective

Stand up the SolidJS + TypeScript + Vite frontend with a clean component/view/service/store/type/util layout and a configurable API base.

## References

- plan.md: §1 (Technology Stack), §2 (Repository Structure), §26 (Frontend Architecture), §40 (Development Commands)

## Prerequisites

- plans/step_01.md (package.json, vite.config.ts, tsconfig.json)

## Tasks

1. Directory layout under `src/client`:
   ```
   components/
   views/
   services/
   stores/
   types/
   utils/
   App.tsx
   main.tsx
   ```

2. `main.tsx` mounts `<App/>` into `#root` with Solid.
3. `App.tsx` placeholder shell: a minimal header/footer region (full layout comes in a later step).
4. TypeScript config: strict mode; Vite config serving on `CLIENT_HOST:CLIENT_PORT` (25002).
5. Configurable API/WebSocket base URLs (plan.md §28):
   - Read from Vite env (`import.meta.env.VITE_API_URL`, `VITE_WS_URL`) with defaults `http://localhost:25001` / `ws://localhost:25001/ws`.
6. Verify dev server runs and compiles cleanly (no runtime errors on the placeholder).

## Acceptance Criteria

- `npm run dev` serves on `http://localhost:25002`.
- `npx tsc --noEmit` passes.
- Base URL configuration exists for API and WebSocket (no hard-coded backend origin scattered through components).
