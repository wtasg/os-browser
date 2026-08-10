import Breadcrumbs from './Breadcrumbs';
import ViewSelector from './ViewSelector';
import { navigationStore } from '../stores/navigation';

// Top navigation bar (plan.md §18, §43): back/forward history controls,
// breadcrumbs, and the global view selector.

export default function NavigationBar() {
  return (
    <div class="nav-bar">
      <div class="nav-history">
        <button
          onClick={navigationStore.goBack}
          disabled={!navigationStore.canGoBack()}
          title="Back"
          aria-label="Back"
        >
          ‹
        </button>
        <button
          onClick={navigationStore.goForward}
          disabled={!navigationStore.canGoForward()}
          title="Forward"
          aria-label="Forward"
        >
          ›
        </button>
      </div>
      <Breadcrumbs />
      <ViewSelector />
    </div>
  );
}
