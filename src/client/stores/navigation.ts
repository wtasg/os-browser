import { createStore } from 'solid-js/store';
import { normalizePath } from '../utils/path';

// Navigation state (plan.md §27): current location + back/forward history.
// Paths are root-relative logical paths (§33).

export interface NavigationState {
  path: string;
  stack: string[];
  forward: string[];
}

export interface NavigationStore {
  state: NavigationState;
  openPath(path: string): void;
  goBack(): void;
  goForward(): void;
  canGoBack(): boolean;
  canGoForward(): boolean;
}

export function createNavigationStore(): NavigationStore {
  const [state, setState] = createStore<NavigationState>({
    path: '/',
    stack: [],
    forward: [],
  });

  function openPath(raw: string): void {
    const path = normalizePath(raw);
    if (path === state.path) {
      return;
    }
    setState({
      path,
      stack: [...state.stack, state.path],
      forward: [],
    });
  }

  function goBack(): void {
    if (state.stack.length === 0) {
      return;
    }
    const previous = state.stack[state.stack.length - 1];
    setState({
      path: previous,
      stack: state.stack.slice(0, -1),
      forward: [state.path, ...state.forward],
    });
  }

  function goForward(): void {
    if (state.forward.length === 0) {
      return;
    }
    const next = state.forward[0];
    setState({
      path: next,
      forward: state.forward.slice(1),
      stack: [...state.stack, state.path],
    });
  }

  return {
    state,
    openPath,
    goBack,
    goForward,
    canGoBack: () => state.stack.length > 0,
    canGoForward: () => state.forward.length > 0,
  };
}

export const navigationStore = createNavigationStore();
