import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { FileInfo } from '../types';

// Filesystem tree state (plan.md §8): lazily loads child directories on
// expand and never walks the whole tree. Keyed by root-relative logical
// path (§33). Independent of the navigation path — the tree shows the
// hierarchy from the home root rather than the current directory.

const TREE_PAGE_SIZE = 200;

export interface TreeState {
  rootLoaded: boolean;
  rootLoading: boolean;
  rootError: string | null;
  expanded: Record<string, boolean>;
  children: Record<string, FileInfo[]>;
  loaded: Record<string, boolean>;
  loading: Record<string, boolean>;
  errors: Record<string, string | undefined>;
}

export interface TreeStore {
  state: TreeState;
  loadRoot(): Promise<void>;
  toggle(path: string): Promise<void>;
  reset(): void;
}

export function createTreeStore(client: typeof api = api): TreeStore {
  const [state, setState] = createStore<TreeState>({
    rootLoaded: false,
    rootLoading: false,
    rootError: null,
    expanded: {},
    children: {},
    loaded: {},
    loading: {},
    errors: {},
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  async function loadChildren(path: string, isRoot: boolean): Promise<void> {
    if (isRoot) {
      setState({ rootLoading: true, rootError: null });
    } else {
      setState('loading', path, true);
      setState('errors', path, undefined);
    }
    try {
      const listing = await client.fsList(path, { pageSize: TREE_PAGE_SIZE });
      setState('children', path, listing.items);
      setState('loaded', path, true);
      if (isRoot) {
        setState({ rootLoaded: true });
      }
    } catch (err) {
      const text = message(err);
      if (isRoot) {
        setState({ rootError: text });
      } else {
        setState('errors', path, text);
        setState('expanded', path, false);
      }
    } finally {
      if (isRoot) {
        setState({ rootLoading: false });
      } else {
        setState('loading', path, false);
      }
    }
  }

  async function loadRoot(): Promise<void> {
    if (state.rootLoaded || state.rootLoading) {
      return;
    }
    await loadChildren('/', true);
  }

  // toggle expands or collapses a directory, fetching its children lazily the
  // first time it is expanded (§8: never load the whole tree eagerly).
  async function toggle(path: string): Promise<void> {
    if (path === '/') {
      return;
    }
    const willExpand = !state.expanded[path];
    if (willExpand && !state.loaded[path] && !state.loading[path]) {
      setState('expanded', path, true);
      await loadChildren(path, false);
      return;
    }
    setState('expanded', path, willExpand);
  }

  function reset(): void {
    setState({
      rootLoaded: false,
      rootLoading: false,
      rootError: null,
      expanded: {},
      children: {},
      loaded: {},
      loading: {},
      errors: {},
    });
  }

  return { state, loadRoot, toggle, reset };
}

export const treeStore = createTreeStore();
