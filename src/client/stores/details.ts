import { createStore } from 'solid-js/store';
import type { FileInfo } from '../types';

// Details panel state (plan.md §18, §27): open/closed plus the selected item.

export interface DetailsState {
  open: boolean;
  item: FileInfo | null;
}

export interface DetailsStore {
  state: DetailsState;
  openDetails(item: FileInfo): void;
  closeDetails(): void;
  toggleDetails(item: FileInfo): void;
}

export function createDetailsStore(): DetailsStore {
  const [state, setState] = createStore<DetailsState>({
    open: false,
    item: null,
  });

  function openDetails(item: FileInfo): void {
    setState({ open: true, item });
  }

  function closeDetails(): void {
    setState({ open: false, item: null });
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
