import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { FileInfo } from '../types';

// Details panel state (plan.md §18, §27, §7): open/closed plus the selected
// item. The listing already knows basic fields, so the panel renders them
// immediately; a background `fsStat` refreshes the details (children count for
// directories, fresh size/mtime) without blocking the UI. Failed refreshes
// surface an inline error while keeping the known data (step 21).

export interface DetailsState {
  open: boolean;
  item: FileInfo | null;
  loading: boolean;
  error: string | null;
}

export interface DetailsStore {
  state: DetailsState;
  openDetails(item: FileInfo): void;
  closeDetails(): void;
  toggleDetails(item: FileInfo): void;
}

export function createDetailsStore(client: typeof api = api): DetailsStore {
  const [state, setState] = createStore<DetailsState>({
    open: false,
    item: null,
    loading: false,
    error: null,
  });

  // Guards against out-of-order fsStat responses when the user selects
  // items quickly: only the latest request may update the panel.
  let requestId = 0;

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  async function refresh(path: string): Promise<void> {
    const id = ++requestId;
    try {
      const fresh = await client.fsStat(path);
      if (id !== requestId || state.item?.path !== path) {
        return;
      }
      setState({ item: fresh, loading: false, error: null });
    } catch (err) {
      if (id !== requestId || state.item?.path !== path) {
        return;
      }
      setState({ loading: false, error: message(err) });
    }
  }

  function openDetails(item: FileInfo): void {
    setState({ open: true, item, loading: true, error: null });
    void refresh(item.path);
  }

  function closeDetails(): void {
    requestId += 1;
    setState({ open: false, item: null, loading: false, error: null });
  }

  function toggleDetails(item: FileInfo): void {
    if (state.open && state.item?.path === item.path) {
      closeDetails();
    } else {
      openDetails(item);
    }
  }

  return { state, openDetails, closeDetails, toggleDetails };
}

export const detailsStore = createDetailsStore();
