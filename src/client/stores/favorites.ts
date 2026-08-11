import { createMemo } from 'solid-js';
import { createStore } from 'solid-js/store';
import { api, ApiError, appPath } from '../services/api';
import type { Favorite } from '../types';

// Favorites store (plan.md §3, §17, §38, §42, §43). The server persists the
// application-path form ("~/..."); callers pass canonical logical paths and
// the store converts with appPath. All favorites are fetched once at boot into
// a derived Set so per-row isFavorite checks run in O(1) during rendering.
// Star toggles are optimistic (§42): local state updates immediately and, on
// API failure, is reverted while the error is surfaced on the store.

export interface FavoritesState {
  favorites: Favorite[];
  loading: boolean;
  loaded: boolean;
  error: string | null;
}

export interface FavoritesStore {
  state: FavoritesState;
  load(): Promise<void>;
  isFavorite(path: string): boolean;
  toggle(path: string, name: string, fileType: string): Promise<void>;
  remove(id: number): Promise<void>;
}

export function createFavoritesStore(client: typeof api = api): FavoritesStore {
  const [state, setState] = createStore<FavoritesState>({
    favorites: [],
    loading: false,
    loaded: false,
    error: null,
  });

  // O(1) lookup set (§17, §43). Derived reactively so star indicators re-render
  // whenever the favorites list changes.
  const pathSet = createMemo(() => new Set(state.favorites.map((f) => f.path)));

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  async function load(): Promise<void> {
    // Fetch once at boot (§3, §43); re-entry (e.g. a toolbar mount) is a no-op
    // once the list is present.
    if (state.loaded && !state.loading) {
      return;
    }
    setState({ loading: true, error: null });
    try {
      const favorites = await client.favoritesList();
      setState({ favorites, loaded: true, loading: false });
    } catch (err) {
      setState({ loading: false, error: message(err) });
    }
  }

  function isFavorite(path: string): boolean {
    return pathSet().has(appPath(path));
  }

  async function toggle(path: string, name: string, fileType: string): Promise<void> {
    const app = appPath(path);
    const idx = state.favorites.findIndex((f) => f.path === app);
    const existing = idx >= 0 ? state.favorites[idx] : undefined;

    if (existing) {
      // Optimistic remove; revert on failure.
      setState('favorites', (list) => list.filter((f) => f.id !== existing.id));
      try {
        const favorites = await client.favoritesDelete(existing.id);
        setState({ favorites, error: null });
      } catch (err) {
        setState('favorites', (list) => {
          const next = [...list];
          next.splice(Math.min(idx, next.length), 0, existing);
          return next;
        });
        setState('error', message(err));
      }
      return;
    }

    // Optimistic add with a temporary negative id; the server-created record
    // replaces it on success, and the whole entry is dropped on failure.
    const temp: Favorite = {
      id: -Date.now(),
      path: app,
      name,
      file_type: fileType,
      favorited_at: new Date().toISOString(),
    };
    setState('favorites', (list) => [temp, ...list]);
    try {
      const created = await client.favoritesAdd({ path: app, name, file_type: fileType });
      setState('favorites', (list) => list.map((f) => (f.id === temp.id ? created : f)));
      setState('error', null);
    } catch (err) {
      setState('favorites', (list) => list.filter((f) => f.id !== temp.id));
      setState('error', message(err));
    }
  }

  async function remove(id: number): Promise<void> {
    const idx = state.favorites.findIndex((f) => f.id === id);
    const existing = idx >= 0 ? state.favorites[idx] : undefined;
    if (!existing) {
      return;
    }
    // Optimistic remove (sidebar / favorites view deletion); revert on failure.
    setState('favorites', (list) => list.filter((f) => f.id !== id));
    try {
      const favorites = await client.favoritesDelete(id);
      setState({ favorites, error: null });
    } catch (err) {
      setState('favorites', (list) => {
        const next = [...list];
        next.splice(Math.min(idx, next.length), 0, existing);
        return next;
      });
      setState('error', message(err));
    }
  }

  return { state, load, isFavorite, toggle, remove };
}

export const favoritesStore = createFavoritesStore();
