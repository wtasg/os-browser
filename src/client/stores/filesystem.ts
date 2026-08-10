import { createStore } from 'solid-js/store';
import { api, ApiError, type Pagination } from '../services/api';
import type { FileInfo, SortDirection, SortField } from '../types';
import { normalizePath } from '../utils/path';

// Filesystem browsing state (plan.md §27, §10, §11, §31).

export const DEFAULT_PAGE_SIZE = 200;

export interface Sort {
  field: SortField;
  direction: SortDirection;
}

export interface FilesystemState {
  path: string;
  items: FileInfo[];
  // complete is false when the listing was streamed/paginated (§31); while
  // false the UI must not claim global sorting applies.
  complete: boolean;
  hasMore: boolean;
  nextCursor: string | null;
  loading: boolean;
  error: string | null;
  selectedPath: string | null;
  sort: Sort;
}

export interface FilesystemStore {
  state: FilesystemState;
  load(path: string): Promise<void>;
  loadMore(): Promise<void>;
  select(path: string | null): void;
  setSort(field: SortField): void;
  sortedItems(): FileInfo[];
}

function compareItems(a: FileInfo, b: FileInfo, field: SortField): number {
  switch (field) {
    case 'name':
      return a.name.localeCompare(b.name, undefined, { sensitivity: 'base' });
    case 'size':
      return a.size - b.size;
    case 'type':
      return a.type.localeCompare(b.type);
    case 'modified':
      return Date.parse(a.modified) - Date.parse(b.modified);
  }
}

export function createFilesystemStore(client: typeof api = api, pageSize = DEFAULT_PAGE_SIZE): FilesystemStore {
  const [state, setState] = createStore<FilesystemState>({
    path: '/',
    items: [],
    complete: true,
    hasMore: false,
    nextCursor: null,
    loading: false,
    error: null,
    selectedPath: null,
    sort: { field: 'name', direction: 'asc' },
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  async function load(path: string): Promise<void> {
    const normalized = normalizePath(path);
    setState({ loading: true, error: null, path: normalized });
    try {
      const listing = await client.fsList(normalized, { pageSize });
      setState({
        items: listing.items,
        hasMore: listing.has_more,
        nextCursor: listing.next_cursor ?? null,
        complete: !listing.has_more,
        selectedPath: null,
        loading: false,
      });
    } catch (err) {
      setState({
        items: [],
        hasMore: false,
        nextCursor: null,
        complete: true,
        loading: false,
        error: message(err),
      });
    }
  }

  async function loadMore(): Promise<void> {
    if (!state.hasMore || state.loading || state.nextCursor === null) {
      return;
    }
    setState({ loading: true, error: null });
    try {
      const opts: Pagination = { pageSize, cursor: state.nextCursor };
      const listing = await client.fsList(state.path, opts);
      setState({
        items: [...state.items, ...listing.items],
        hasMore: listing.has_more,
        nextCursor: listing.next_cursor ?? null,
        complete: !listing.has_more,
        loading: false,
      });
    } catch (err) {
      setState({
        loading: false,
        error: message(err),
      });
    }
  }

  function select(path: string | null): void {
    setState('selectedPath', path);
  }

  function setSort(field: SortField): void {
    const direction: SortDirection =
      state.sort.field === field && state.sort.direction === 'asc' ? 'desc' : 'asc';
    setState('sort', { field, direction });
  }

  // Sorting is frontend-side (§10). It applies to what is loaded; when
  // complete is false the caller should surface the partial-data caveat (§31).
  function sortedItems(): FileInfo[] {
    const { field, direction } = state.sort;
    const items = [...state.items];
    items.sort((a, b) => {
      const cmp = compareItems(a, b, field);
      return direction === 'asc' ? cmp : -cmp;
    });
    return items;
  }

  return { state, load, loadMore, select, setSort, sortedItems };
}

export const filesystemStore = createFilesystemStore();
