import { createSignal, Show } from 'solid-js';
import { searchStore } from '../stores/search';
import { viewStore } from '../stores/view';

// SearchBar (plan.md §4, §13): a compact persistent search control in the top
// bar, visible on every page. `[ Search... ] [Filename ▼]` — the mode
// selector toggles Filename (default) / Text (grep). Submitting updates the
// search store and navigates the main region to the Search view. Search is
// always scoped to the user's exposed filesystem root (§4). The initial mode
// and result cap come from the settings store (applied at boot, step 03).

export default function SearchBar() {
  const [open, setOpen] = createSignal(false);
  const text = () => searchStore.state.text;

  function submit(): void {
    if (searchStore.state.query.trim() === '') {
      return;
    }
    viewStore.setPage('search');
    void searchStore.run();
  }

  function selectMode(next: boolean): void {
    setOpen(false);
    const changed = next !== searchStore.state.text;
    searchStore.setText(next);
    if (changed && searchStore.state.query.trim() !== '') {
      viewStore.setPage('search');
      void searchStore.run();
    }
  }

  return (
    <form
      class="search-bar"
      data-testid="global-search"
      onSubmit={(e) => {
        e.preventDefault();
        submit();
      }}
      role="search"
    >
      <input
        class="search-input"
        value={searchStore.state.query}
        onInput={(e) => searchStore.setQuery((e.target as HTMLInputElement).value)}
        placeholder={text() ? 'Search file contents…' : 'Search…'}
        aria-label="Search query"
      />
      <div class="search-mode">
        <button
          type="button"
          class="search-mode-toggle"
          data-testid="search-mode-toggle"
          onClick={() => setOpen((o) => !o)}
          aria-haspopup="listbox"
          aria-expanded={open()}
          title="Search mode"
          aria-label="Search mode"
        >
          {text() ? 'Text' : 'Filename'} <span aria-hidden="true">▼</span>
        </button>
        <Show when={open()}>
          <div class="search-mode-menu" role="listbox" aria-label="Search mode">
            <button
              type="button"
              role="option"
              data-testid="search-mode-filename"
              aria-selected={!text()}
              class={!text() ? 'search-tool active' : 'search-tool'}
              onClick={() => selectMode(false)}
            >
              Filename
            </button>
            <button
              type="button"
              role="option"
              data-testid="search-mode-text"
              aria-selected={text()}
              class={text() ? 'search-tool active' : 'search-tool'}
              onClick={() => selectMode(true)}
            >
              Text
            </button>
          </div>
        </Show>
      </div>
      <Show when={searchStore.state.running}>
        <span class="search-running" role="status">
          Searching…
        </span>
      </Show>
    </form>
  );
}
