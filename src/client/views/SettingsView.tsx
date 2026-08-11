import { createEffect, createSignal, For, Show } from 'solid-js';
import { applySettingsToStores, SETTINGS_DEFAULTS, settingsStore } from '../stores/settings';
import { viewStore } from '../stores/view';
import type { Settings } from '../types';

// Settings view (plan.md §11, §12, step 07): a tabbed form over the persisted
// settings model. The tab list is data-driven so additional tabs can be added
// later; only settings backed by real application behavior are exposed (§11).
// The server owns validation + persistence (update() sends the full model via
// PUT /api/settings); the form edits a local pending copy. The nav-bar Hidden
// toggle writes to the store directly — the seeding effect below never
// clobbers the form's in-progress edits (dirty flag).

type SettingsTab = 'view' | 'search';

const TABS: { id: SettingsTab; label: string }[] = [
  { id: 'view', label: 'View' },
  { id: 'search', label: 'Search' },
];

const VIEW_OPTIONS: { value: Settings['default_view']; label: string }[] = [
  { value: 'list', label: 'List' },
  { value: 'tree', label: 'Tree' },
  { value: 'directory', label: 'Directory' },
];

const SEARCH_MODE_OPTIONS: { value: Settings['default_search_mode']; label: string }[] = [
  { value: 'filename', label: 'File name' },
  { value: 'text', label: 'File contents' },
];

const MAX_RESULTS_OPTIONS: Settings['max_search_results'][] = [50, 100, 250, 500];

export default function SettingsView() {
  const s = () => settingsStore.state;
  const [tab, setTab] = createSignal<SettingsTab>('view');
  const [pending, setPending] = createSignal<Settings>({ ...SETTINGS_DEFAULTS });
  const [dirty, setDirty] = createSignal(false);
  const [saved, setSaved] = createSignal(false);

  // Seed the form whenever the persisted model changes (boot load, successful
  // save) — but never clobber in-progress edits from the nav-bar Hidden toggle.
  createEffect(() => {
    if (viewStore.state.page === 'settings' && s().loaded && !dirty()) {
      setPending({ ...s().settings });
    }
  });

  function patch<K extends keyof Settings>(key: K, value: Settings[K]): void {
    setDirty(true);
    setSaved(false);
    setPending((p) => ({ ...p, [key]: value }));
  }

  async function save(): Promise<void> {
    await settingsStore.update({ ...pending() });
    // Re-apply the persisted values to the live stores immediately (step 07
    // task 4) — a saved default view / search mode takes effect right away,
    // not only after a reload.
    applySettingsToStores(settingsStore.state.settings);
    setDirty(false);
    setSaved(true);
    setPending({ ...settingsStore.state.settings });
  }

  return (
    <div class="settings-view">
      <h1>Settings</h1>

      <Show when={s().error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>

      <Show when={!s().loaded && s().loading}>
        <p class="state-info">Loading settings…</p>
      </Show>

      <div class="settings-tabs" role="tablist" aria-label="Settings sections">
        <For each={TABS}>
          {(item) => (
            <button
              id={`settings-tab-${item.id}`}
              data-testid={`settings-tab-${item.id}`}
              role="tab"
              aria-selected={tab() === item.id}
              aria-controls={`settings-panel-${item.id}`}
              class={tab() === item.id ? 'settings-tab active' : 'settings-tab'}
              onClick={() => setTab(item.id)}
            >
              {item.label}
            </button>
          )}
        </For>
      </div>

      <Show when={tab() === 'view'}>
        <div
          id="settings-panel-view"
          role="tabpanel"
          aria-labelledby="settings-tab-view"
          class="settings-form"
        >
          <label class="settings-row">
            <input
              type="checkbox"
              data-testid="settings-show-hidden"
              checked={pending().show_hidden}
              onChange={(e) => patch('show_hidden', e.currentTarget.checked)}
            />
            Show hidden files by default
          </label>

          <div class="settings-row">
            <span class="settings-label">Default view</span>
            <div class="settings-options" role="radiogroup" aria-label="Default view">
              <For each={VIEW_OPTIONS}>
                {(option) => (
                  <label>
                    <input
                      type="radio"
                      name="default-view"
                      checked={pending().default_view === option.value}
                      onChange={() => patch('default_view', option.value)}
                    />
                    {option.label}
                  </label>
                )}
              </For>
            </div>
          </div>
        </div>
      </Show>

      <Show when={tab() === 'search'}>
        <div
          id="settings-panel-search"
          role="tabpanel"
          aria-labelledby="settings-tab-search"
          class="settings-form"
        >
          <div class="settings-row">
            <span class="settings-label">Default search mode</span>
            <div class="settings-options" role="radiogroup" aria-label="Default search mode">
              <For each={SEARCH_MODE_OPTIONS}>
                {(option) => (
                  <label>
                    <input
                      type="radio"
                      name="default-search-mode"
                      checked={pending().default_search_mode === option.value}
                      onChange={() => patch('default_search_mode', option.value)}
                    />
                    {option.label}
                  </label>
                )}
              </For>
            </div>
          </div>

          <label class="settings-row">
            <span class="settings-label">Maximum search results</span>
            <select
              value={pending().max_search_results}
              onChange={(e) =>
                patch(
                  'max_search_results',
                  Number(e.currentTarget.value) as Settings['max_search_results'],
                )
              }
            >
              <For each={MAX_RESULTS_OPTIONS}>
                {(option) => <option value={option}>{option}</option>}
              </For>
            </select>
          </label>
        </div>
      </Show>

      <div class="settings-actions">
        <button
          class="settings-save"
          data-testid="settings-save"
          onClick={() => void save()}
          disabled={!dirty() || s().loading}
          title="Save settings"
          aria-label="Save settings"
        >
          Save
        </button>
        <Show when={s().loading}>
          <span class="settings-status">Saving…</span>
        </Show>
        <Show when={saved() && !s().loading}>
          <span class="settings-status">Saved</span>
        </Show>
      </div>
    </div>
  );
}
