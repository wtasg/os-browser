import { createStore } from 'solid-js/store';
import type { ViewMode } from '../types';

// Global view + sidebar state (plan.md §8, §17, §45). The view mode is shared
// across all pages, not per-directory.

export interface ViewState {
  mode: ViewMode;
  sidebarCollapsed: boolean;
}

export interface ViewStore {
  state: ViewState;
  setMode(mode: ViewMode): void;
  toggleSidebar(): void;
  setSidebar(collapsed: boolean): void;
}

export function createViewStore(): ViewStore {
  const [state, setState] = createStore<ViewState>({
    mode: 'list',
    sidebarCollapsed: false,
  });

  return {
    state,
    setMode: (mode) => setState('mode', mode),
    toggleSidebar: () => setState('sidebarCollapsed', !state.sidebarCollapsed),
    setSidebar: (collapsed) => setState('sidebarCollapsed', collapsed),
  };
}

export const viewStore = createViewStore();
