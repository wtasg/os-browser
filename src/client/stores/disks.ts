import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { Disk } from '../types';

// Disk/filesystem state (§27, §19). Refreshed on page entry and on
// disk.changed events; race-guarded so a stale response (e.g. an older page
// entry load finishing after a disk.changed reload) never wins.

export interface DisksState {
  items: Disk[];
  loading: boolean;
  error: string | null;
}

export interface DisksStore {
  state: DisksState;
  load(): Promise<void>;
}

export function createDisksStore(client: typeof api = api): DisksStore {
  const [state, setState] = createStore<DisksState>({
    items: [],
    loading: false,
    error: null,
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  let requestId = 0;

  async function load(): Promise<void> {
    const id = ++requestId;
    setState({ loading: true, error: null });
    try {
      const items = await client.disks();
      if (id !== requestId) {
        return;
      }
      setState({ items, loading: false });
    } catch (err) {
      if (id !== requestId) {
        return;
      }
      setState({ loading: false, error: message(err) });
    }
  }

  return { state, load };
}

export const disksStore = createDisksStore();
