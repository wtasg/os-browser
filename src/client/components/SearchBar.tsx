import { Show } from 'solid-js';
import { navigationStore } from '../stores/navigation';
import { searchStore } from '../stores/search';

// SearchBar (plan.md §12, step 23): filename (find) vs content (grep) mode,
// whole-home vs current-directory scope, and a submit that drives the search
// store. Running state is shown inline for feedback (§30).

export default function SearchBar() {
  const text = () => searchStore.state.text;
  const scoped = () => searchStore.state.root !== '/';

  function submit(): void {
    if (searchStore.state.query.trim() !== '') {
      void searchStore.run();
    }
  }

  function selectMode(next: boolean): void {
    const changed = next !== searchStore.state.text;
    searchStore.setText(next);
    if (changed && searchStore.state.query.trim() !== '') {
      void searchStore.run();
    }
  }

  function selectScope(all: boolean): void {
    const root = all ? '/' : navigationStore.state.path;
    if (root === searchStore.state.root) {
      return;
    }
    searchStore.setRoot(root);
    if (searchStore.state.query.trim() !== '') {
      void searchStore.run();
    }
  }

  return (
    <form
      class="search-bar"
      onSubmit={(e) => {
        e.preventDefault();
        submit();
      }}
      role="search"
    >
      <div class="search-mode" role="group" aria-label="Search type">
        <button
          type="button"
          class={text() ? 'search-tool active' : 'search-tool'}
          onClick={() => selectMode(true)}
          title="Search file contents (grep)"
        >
          Text
        </button>
        <button
          type="button"
          class={!text() ? 'search-tool active' : 'search-tool'}
          onClick={() => selectMode(false)}
          title="Search file and folder names (find)"
        >
          Filename
        </button>
      </div>
      <input
        class="search-input"
        value={searchStore.state.query}
        onInput={(e) => searchStore.setQuery((e.target as HTMLInputElement).value)}
        placeholder={text() ? 'Search file contents…' : 'Search file or folder names…'}
        aria-label="Search query"
      />
      <div class="search-scope" role="group" aria-label="Search scope">
        <button
          type="button"
          class={!scoped() ? 'search-tool active' : 'search-tool'}
          onClick={() => selectScope(true)}
          title="Search the whole home directory"
        >
          All files
        </button>
        <button
          type="button"
          class={scoped() ? 'search-tool active' : 'search-tool'}
          onClick={() => selectScope(false)}
          title={`Search inside ${navigationStore.state.path}`}
        >
          Current folder
        </button>
      </div>
      <button type="submit" class="search-go">
        Search
      </button>
      <Show when={searchStore.state.running}>
        <span class="search-running" role="status">
          Searching…
        </span>
      </Show>
    </form>
  );
}
