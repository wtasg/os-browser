# Step 07: Frontend — Settings View

## Objective

Implement the tabbed Settings view and the save/persist flow so the four typed settings are editable and applied to the running application.

## References

- plan.md: §11 (Settings View — tabbed architecture), §12 (typed settings model + persistence), §29 (settings.spec.ts behavior), §37 (Frontend Architecture Requirements — `SettingsView.tsx`), §44 (File Matrix — `SettingsView.tsx`, `stores/settings.ts`, `App.tsx`)

## Prerequisites

- plans/2/step_02.md (backend typed settings API), plans/2/step_03.md (typed settings store), plans/2/step_05.md (gear button in top bar)

## Tasks

1. **`src/client/views/SettingsView.tsx`** (NEW) — tabbed view with the initial tabs (plan.md §11):
   - **View tab**:
     - `show_hidden` — "Show hidden files by default" toggle.
     - `default_view` — List / Tree / Directory selector.
   - **Search tab**:
     - `default_search_mode` — Filename / Text selector.
     - `max_search_results` — 50 / 100 / 250 / 500 selector.
   - Only expose settings backed by actual application behavior (§11).
   - Tab architecture must allow additional tabs later (keep the tab list data-driven or easily extensible).

2. **Routing** — `src/client/App.tsx`: add a `Match` rendering `SettingsView` when `page === 'settings'`. The gear button (`data-testid="settings-button"`, Step 05) navigates here.

3. **Save & persist** (plan.md §12):
   - On save, call `settingsStore.update(...)` → `PUT /api/settings` with the full typed model; surface success/error states.
   - `show_hidden` is also used live by the Hidden toggle (Step 06); the Settings save persists it as the default.

4. **Apply settings on boot and on change**:
   - Boot already loads settings (Step 03); apply `default_view` to `viewStore.state.mode`, `show_hidden` to the Hidden toggle, and `default_search_mode` / `max_search_results` to the search store defaults.
   - After saving from the Settings view, re-apply the persisted values to the live stores immediately.

5. **Accessibility** (§41): tabs and controls get `title`/`aria-label`; tab `aria-selected`/`aria-controls` wiring.

6. **Verify** — `npx tsc --noEmit` and `npm run build` pass; manual smoke: change "Show hidden files by default", save, reload → Hidden toggle defaults ON.

## Acceptance Criteria

- Settings view opens from the gear button; View and Search tabs render and switch cleanly.
- Each setting is editable and persisted via `PUT /api/settings`; reload restores saved values (defaults applied centrally).
- Saved settings are applied to the live app state (view mode, hidden toggle, search mode/cap).
- `npm run build` passes.
