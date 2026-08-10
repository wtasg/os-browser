import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { Settings } from '../types';

// Application settings, loaded from /api/settings (§27).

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
  set(key: string, value: unknown): void;
}

export function createSettingsStore(client: typeof api = api): SettingsStore {
  const [state, setState] = createStore<SettingsState>({
    settings: {},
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

  function set(key: string, value: unknown): void {
    setState('settings', key, value);
  }

  return { state, load, update, set };
}

export const settingsStore = createSettingsStore();
