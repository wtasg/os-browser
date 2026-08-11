import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import { searchStore } from './search';
import { viewStore } from './view';
import type { Settings } from '../types';

// Application settings model (plan.md §12). The server owns validation and
// persistence; this store mirrors the backend defaults so state always carries
// a complete, typed model even before /api/settings resolves. `set` is a local
// in-memory toggle (e.g. the Hidden control) that does not persist until
// `update` sends the model to the server.

export const SETTINGS_DEFAULTS: Settings = {
  show_hidden: false,
  default_view: 'list',
  default_search_mode: 'filename',
  max_search_results: 100,
};

// applySettingsToStores pushes the persisted model onto the live stores that
// consume it (plan.md §12, step 07 task 4): default view mode, default search
// mode, and the search result cap. It runs on boot and again after a Settings
// save so saved defaults take effect immediately, not only after reload.
// show_hidden is intentionally omitted — the list/tree/directory and search
// views read it directly from settingsStore (§10), so it is already live.
export function applySettingsToStores(s: Settings): void {
  viewStore.setMode(s.default_view);
  searchStore.setText(s.default_search_mode === 'text');
  searchStore.setMaxResults(s.max_search_results);
}

export interface SettingsState {
  settings: Settings;
  loaded: boolean;
  loading: boolean;
  error: string | null;
}

export interface SettingsStore {
  state: SettingsState;
  load(): Promise<void>;
  update(updates: Settings): Promise<void>;
  set<K extends keyof Settings>(key: K, value: Settings[K]): void;
}

export function createSettingsStore(client: typeof api = api): SettingsStore {
  const [state, setState] = createStore<SettingsState>({
    settings: { ...SETTINGS_DEFAULTS },
    loaded: false,
    loading: false,
    error: null,
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  async function load(): Promise<void> {
    setState({ loading: true, error: null });
    try {
      const settings = await client.settingsGet();
      setState({ settings, loaded: true, loading: false });
    } catch (err) {
      setState({ loading: false, error: message(err) });
    }
  }

  async function update(updates: Settings): Promise<void> {
    setState({ loading: true, error: null });
    try {
      const merged = await client.settingsPut(updates);
      setState({ settings: merged, loaded: true, loading: false });
    } catch (err) {
      setState({ loading: false, error: message(err) });
    }
  }

  function set<K extends keyof Settings>(key: K, value: Settings[K]): void {
    setState('settings', key, value);
  }

  return { state, load, update, set };
}

export const settingsStore = createSettingsStore();
