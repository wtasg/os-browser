import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { RecentFile } from '../types';

// Recent files list (§13, §27). Newest first; the backend enforces the bound,
// upserts on reopen (no duplicate rows), and the client mirrors the server's
// cap so the UI can show "latest N" when the list is full.

export const RECENT_LIMIT = 50;

export interface RecentState {
  items: RecentFile[];
  loading: boolean;
  error: string | null;
  // truncated is true when the returned list hit the cap (§13: the server
  // keeps only the N most recent; the UI surfaces the caveat).
  truncated: boolean;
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
    truncated: false,
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  // Guards against out-of-order responses: an entry-page load must not
  // overwrite the fresher list returned by an add(), and vice versa.
  let requestId = 0;

  async function load(): Promise<void> {
    const id = ++requestId;
    setState({ loading: true, error: null });
    try {
      const items = await client.recentList(RECENT_LIMIT);
      if (id !== requestId) {
        return;
      }
      setState({ items, truncated: items.length >= RECENT_LIMIT, loading: false });
    } catch (err) {
      if (id !== requestId) {
        return;
      }
      setState({ loading: false, error: message(err) });
    }
  }

  async function add(path: string, fileType?: string): Promise<void> {
    const id = ++requestId;
    try {
      // The server returns the full updated list, so reopening a file moves it
      // to the top of the stored list without a second fetch (§13).
      const items = await client.recentAdd(path, fileType);
      if (id !== requestId) {
        return;
      }
      setState({ items, truncated: items.length >= RECENT_LIMIT, loading: false, error: null });
    } catch (err) {
      if (id !== requestId) {
        return;
      }
      setState({ loading: false, error: message(err) });
    }
  }

  return { state, load, add };
}

export const recentStore = createRecentStore();
