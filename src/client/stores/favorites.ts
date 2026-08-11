import { createStore } from 'solid-js/store';
import { api, ApiError, appPath } from '../services/api';
import type { Favorite } from '../types';

// Favorites store (plan.md §15). The server persists the application-path
// form ("~/..."); navigation needs the canonical logical form, so the store
// converts with fromAppPath. The list is loaded once on startup and kept in
// sync through the toolbar dropdown and the details-panel star toggle.

export interface FavoritesState {
  items: Favorite[];
  loading: boolean;
  error: string | null;
}

export interface FavoritesStore {
  state: FavoritesState;
  load(): Promise<void>;
  add(path: string): Promise<void>;
  remove(id: number): Promise<void>;
  // isFavoritePath reports whether the given logical path is favorited.
  isFavoritePath(path: string): boolean;
  // favoritePathFor returns the stored favorite for a logical path.
  favoritePath(path: string): Favorite | undefined;
}

export function createFavoritesStore(client: typeof api = api): FavoritesStore {
  const [state, setState] = createStore<FavoritesState>({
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
      const items = await client.favoritesList();
      setState({ items, loading: false });
    } catch (err) {
      setState({ loading: false, error: message(err) });
    }
  }

  async function add(path: string): Promise<void> {
    try {
      await client.favoriteAdd(path);
      await load();
    } catch (err) {
      setState({ error: message(err) });
    }
  }

  async function remove(id: number): Promise<void> {
    try {
      // The server returns the updated list, so no refetch is needed.
      const items = await client.favoriteRemove(id);
      setState({ items, error: null });
    } catch (err) {
      setState({ error: message(err) });
    }
  }

  function favoritePath(path: string): Favorite | undefined {
    const app = appPath(path);
    return state.items.find((f) => f.path === app);
  }

  function isFavoritePath(path: string): boolean {
    return favoritePath(path) !== undefined;
  }

  return { state, load, add, remove, isFavoritePath, favoritePath };
}

export const favoritesStore = createFavoritesStore();
