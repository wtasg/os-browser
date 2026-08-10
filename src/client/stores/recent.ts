import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { RecentFile } from '../types';

// Recent files list (§27). Newest first; the backend enforces the bound.

export interface RecentState {
  items: RecentFile[];
  loading: boolean;
  error: string | null;
}

export interface RecentStore {
  state: RecentState;
  load(): Promise<void>;
  add(path: string, fileType?: string): Promise<void>;
}

export function createRecentStore(client: typeof api = api): RecentStore {
  const [state, setState] = createStore<RecentState>({
    items: [],
    loading: false,
    error: null,
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  async function load(): Promise<void> {
    setState({ loading: true, error: null });
    try {
      const items = await client.recentList();
      setState({ items, loading: false });
    } catch (err) {
      setState({ loading: false, error: message(err) });
    }
  }

  async function add(path: string, fileType?: string): Promise<void> {
    try {
      const items = await client.recentAdd(path, fileType);
      setState({ items });
    } catch (err) {
      setState({ error: message(err) });
    }
  }

  return { state, load, add };
}

export const recentStore = createRecentStore();
