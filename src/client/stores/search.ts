import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { SearchResult } from '../types';

// Search state (§27): query, scope root, text-vs-filename mode, results, running.

export interface SearchState {
  query: string;
  root: string;
  text: boolean;
  results: SearchResult[];
  running: boolean;
  error: string | null;
}

export interface SearchStore {
  state: SearchState;
  setQuery(query: string): void;
  setRoot(root: string): void;
  setText(text: boolean): void;
  run(): Promise<void>;
  clear(): void;
}

export function createSearchStore(client: typeof api = api): SearchStore {
  const [state, setState] = createStore<SearchState>({
    query: '',
    root: '/',
    text: false,
    results: [],
    running: false,
    error: null,
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  async function run(): Promise<void> {
    const { query, root, text } = state;
    if (query.trim() === '') {
      return;
    }
    setState({ running: true, error: null });
    try {
      const fn = text ? client.fsTextSearch : client.fsSearch;
      const results = await fn({ query, root });
      setState({ results, running: false });
    } catch (err) {
      setState({ running: false, error: message(err) });
    }
  }

  return {
    state,
    setQuery: (query) => setState('query', query),
    setRoot: (root) => setState('root', root),
    setText: (text) => setState('text', text),
    run,
    clear: () => setState({ query: '', results: [], error: null }),
  };
}

export const searchStore = createSearchStore();
