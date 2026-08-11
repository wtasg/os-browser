import { For } from 'solid-js';
import { navigationStore } from '../stores/navigation';

// Breadcrumb trail for the current logical path (§33). Each crumb navigates to
// its prefix; the active crumb is the current location.

export default function Breadcrumbs() {
  const segments = () => {
    const path = navigationStore.state.path;
    const parts = path.split('/').filter(Boolean);
    return parts.map((_, index) => '/' + parts.slice(0, index + 1).join('/'));
  };

  return (
    <nav class="breadcrumbs" aria-label="Breadcrumbs" data-testid="breadcrumbs">
      <button
        class={navigationStore.state.path === '/' ? 'crumb active' : 'crumb'}
        onClick={() => navigationStore.openPath('/')}
      >
        Home
      </button>
      <For each={segments()}>
        {(prefix) => (
          <>
            <span class="crumb-sep">/</span>
            <button
              class={navigationStore.state.path === prefix ? 'crumb active' : 'crumb'}
              onClick={() => navigationStore.openPath(prefix)}
            >
              {prefix.split('/').pop()}
            </button>
          </>
        )}
      </For>
    </nav>
  );
}
