import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { Disk } from '../types';

// Disk/filesystem state (§27, §19).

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

  async function load(): Promise<void> {
    setState({ loading: true, error: null });
    try {
      const items = await client.disks();
      setState({ items, loading: false });
    } catch (err) {
      setState({ loading: false, error: message(err) });
    }
  }

  return { state, load };
}

export const disksStore = createDisksStore();
