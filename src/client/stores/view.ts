import { createStore } from 'solid-js/store';
import type { ActivePage, ViewMode } from '../types';

// Global view + sidebar state (plan.md §8, §17, §45). The view mode is shared
// across all pages, not per-directory. `page` selects the top-level view
// rendered in the main content region (filesystem | disks | network | recent |
// search | favorites | settings). The page union type lives in
// types/index.ts; step_03 only extends the union, no behavior changes here.

export interface ViewState {
  mode: ViewMode;
  sidebarCollapsed: boolean;
  page: ActivePage;
}

export interface ViewStore {
  state: ViewState;
  setMode(mode: ViewMode): void;
  setPage(page: ActivePage): void;
  toggleSidebar(): void;
  setSidebar(collapsed: boolean): void;
}

export function createViewStore(): ViewStore {
  const [state, setState] = createStore<ViewState>({
    mode: 'list',
    sidebarCollapsed: false,
    page: 'filesystem',
  });

  return {
    state,
    setMode: (mode) => setState('mode', mode),
    setPage: (page) => setState('page', page),
    toggleSidebar: () => setState('sidebarCollapsed', !state.sidebarCollapsed),
    setSidebar: (collapsed) => setState('sidebarCollapsed', collapsed),
  };
}

export const viewStore = createViewStore();
