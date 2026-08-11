# Step 07 Execution Log

Status: **Implemented** — Date: 2026-08-11
(Execution record only — verification is performed separately by the reviewer.)

## Objective

Implement the tabbed Settings view and the save/persist flow so the four typed settings are editable, persisted via `PUT /api/settings`, and applied to the running application immediately (plan.md §11, §12, step 07).

Most of the Settings view already landed during step 05 (brought forward so the gear button had a target). This step closed the remaining gaps: applying saved settings to the live stores immediately on save, and an accessibility pass on the Save control.

## Files

### Modified

| Path | Change |
| --- | --- |
| `src/client/stores/settings.ts` | Added `applySettingsToStores(settings)` — the single shared application point for the persisted model (`default_view` → view mode, `default_search_mode` → search mode, `max_search_results` → search cap). Deliberately does not push `show_hidden`: the list/tree/directory and search views read it directly from `settingsStore` (§10), so it is already live. |
| `src/client/App.tsx` | Replaced the module-local boot `applySettings` with the shared `applySettingsToStores` (still invoked once on boot after settings load). Dropped the now-unused `searchStore` import. |
| `src/client/views/SettingsView.tsx` | After a successful `settingsStore.update()`, calls `applySettingsToStores(...)` so saved defaults take effect immediately (step 07 task 4). Added `title`/`aria-label` to the Save button (§41). |

### Already in place from step 05

| Path | What was pre-built |
| --- | --- |
| `src/client/views/SettingsView.tsx` | Data-driven tab list (`view`/`search`) with `role=tablist`/`tab`/`tabpanel`, `aria-selected`, `aria-controls`, `aria-labelledby`; View tab (show_hidden, default_view), Search tab (default_search_mode, max_search_results); local `pending` copy + dirty-guarded seeding; success ("Saved") / in-flight ("Saving…") / error states. |
| `src/client/App.tsx` | `<Match when={page() === 'settings'}>` routing. |
| `src/client/index.css` | Settings page + tabs styling. |

## Design

- **Single application point.** Boot (App.tsx) and save (SettingsView) both funnel through `applySettingsToStores` in the settings store. The settings store owning the mapping keeps the logic in one place and avoids App↔View duplication. There is no import cycle: `search.ts`/`view.ts` do not import settings.
- **Immediate apply on save.** `viewStore.setMode(default_view)` switches the live view mode the moment the user saves; `searchStore.setText`/`setMaxResults` update the search control and result cap. Because `setMode` does not touch `page`, the user stays on the Settings page after saving.
- **show_hidden excluded by design.** The nav-bar Hidden toggle and all four hidden-filtering views read `settingsStore.state.settings.show_hidden` reactively; pushing it again from here would be redundant. This is documented in the function's comment so future readers don't "fix" it incorrectly.
- **Tab architecture is data-driven** (`TABS` array), so a future tab is a one-array-entry change plus a `<Show when={tab() === '...'}>` panel (plan.md §11).

## Challenges

1. **Avoiding a blanket effect.** A `createEffect` watching the whole settings object would re-apply `default_view` on every change — including the nav-bar Hidden toggle's local `set()`, which would yank the user's manually-selected view mode back to the default. The trigger is therefore the explicit save path, not reactive observation of the settings object.
2. **Pulling settings application out of App.tsx** without creating an import cycle or leaving the boot path and the save path divergent — solved by exporting the function from the settings store and calling it from both sites.

## Caveats

- Saving a new `default_view` changes the live view mode while the user is still on the Settings page; the change is visible when navigating back to the filesystem. This matches step 07 task 4 ("re-apply the persisted values ... immediately").
- `show_hidden` saved from Settings only affects the Hidden toggle's default/initial state on next boot; during the session the toggle keeps its live value (per §29's reload-based test). No code change needed — the toggle reads the persisted value on reload through the boot path.

## Verification Results (execution-only)

- `npm run build` (tsc `--noEmit` + vite) — passes (57 modules).
- No CSS changes in this step; bundle output unchanged apart from the JS hash.
- Reviewer smoke per step_07 acceptance: gear opens Settings; View/Search tabs switch; edit + Save persists via `PUT /api/settings`; saved default view/search mode apply immediately; reload restores saved values; `aria-selected`/`aria-controls` present.

## Notes for the Next Steps

- **Step 08**: MarkdownViewer fix (`innerHTML={renderedHtml()}` memo) and FilePreview close-button reposition to the immediate left of the filename — small isolated preview-component changes.
- **Step 09**: `security.md` authoring + `FILESYSTEM_ROOT` override verification (config already supports it per plan.md §35).
- **Step 10**: Playwright E2E suite; `settings.spec.ts` (§29) will drive the gear → tabs → save → reload flow against the isolated test root.
