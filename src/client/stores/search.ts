import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { SearchResult } from '../types';

// Search state (§12, §27): query, scope root, text-vs-filename mode, results,
// running, and a truncated flag set when the backend hits the result cap so
// the UI can surface the partial-data caveat (§31). Queries are race-guarded:
// mode/scope switches or rapid re-submits must not let a stale response
// overwrite a newer one.

export const SEARCH_MAX_RESULTS = 200;

export interface SearchState {
  query: string;
  root: string;
  text: boolean;
  results: SearchResult[];
  running: boolean;
  error: string | null;
  truncated: boolean;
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
    truncated: false,
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  // Guards against out-of-order responses: only the latest run() may commit
  // results or clear the running flag (§30 — failures must never crash the
  // app; stale responses must never overwrite newer ones).
  let requestId = 0;

  async function run(): Promise<void> {
    const { query, root, text } = state;
    if (query.trim() === '') {
      return;
    }
    const id = ++requestId;
    setState({ running: true, error: null, truncated: false });
    try {
      const fn = text ? client.fsTextSearch : client.fsSearch;
      const results = await fn({ query, root, maxResults: SEARCH_MAX_RESULTS });
      if (id !== requestId) {
        return;
      }
      setState({
        results,
        truncated: results.length >= SEARCH_MAX_RESULTS,
        running: false,
      });
    } catch (err) {
      if (id !== requestId) {
        return;
      }
      setState({ running: false, error: message(err) });
    }
  }

  return {
    state,
    setQuery: (query) => setState('query', query),
    setRoot: (root) => setState('root', root),
    setText: (text) => setState('text', text),
    run,
    clear: () => {
      requestId += 1;
      setState({ query: '', results: [], error: null, truncated: false, running: false });
    },
  };
}

export const searchStore = createSearchStore();
