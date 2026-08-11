import { createEffect, Match, Show, Switch } from 'solid-js';
import DirectoryView, { type GridEntry, type GridStatus } from '../components/DirectoryView';
import FileList from '../components/FileList';
import FilePreview from '../components/FilePreview';
import FileTree from '../components/FileTree';
import { detailsStore } from '../stores/details';
import { filesystemStore } from '../stores/filesystem';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { settingsStore } from '../stores/settings';
import { viewStore } from '../stores/view';
import { typeIcon } from '../utils/icons';
import { isHiddenName } from '../utils/path';
import type { FileInfo } from '../types';

// FilesView: the primary file browser (plan.md §7). Loads the current
// navigation path through the filesystem store and renders the global view
// mode (list | tree | directory, §8). The grid is fed through a generic
// entry mapping so the same component can render other listings later (§45).

export default function FilesView() {
  createEffect(() => {
    void filesystemStore.load(navigationStore.state.path);
  });

  // Selection resets to null when a new listing loads; the details panel
  // closes with it (plan.md §43: selection cleared ⇒ panel dismissed).
  createEffect(() => {
    if (filesystemStore.state.selectedPath === null) {
      detailsStore.closeDetails();
    }
  });

  function open(item: FileInfo): void {
    if (item.type === 'directory') {
      navigationStore.openPath(item.path);
    } else {
      void previewStore.open(item.path);
    }
  }

  function select(item: FileInfo): void {
    filesystemStore.select(item.path);
    detailsStore.openDetails(item);
  }

  const entries = (): GridEntry<FileInfo>[] => {
    const showHidden = settingsStore.state.settings.show_hidden;
    return filesystemStore
      .sortedItems()
      .filter((item) => showHidden || !isHiddenName(item.name))
      .map((item) => ({
        key: item.path,
        label: item.name,
        icon: typeIcon(item.type),
        isFolder: item.type === 'directory',
        data: item,
      }));
  };

  // "Empty" is presentation-aware: a folder whose entries are all hidden (and
  // hidden files are hidden) is not empty — the grid just has nothing visible.
  const status = (): GridStatus => {
    if (filesystemStore.state.error) {
      return { kind: 'error', text: filesystemStore.state.error };
    }
    if (filesystemStore.state.loading && filesystemStore.state.items.length === 0) {
      return { kind: 'loading' };
    }
    if (!filesystemStore.state.loading && filesystemStore.state.items.length === 0) {
      return { kind: 'empty', text: 'This folder is empty.' };
    }
    if (!filesystemStore.state.loading && entries().length === 0) {
      return { kind: 'empty', text: 'No visible items — hidden files are hidden.' };
    }
    return null;
  };

  const partial = (): boolean =>
    !filesystemStore.state.complete && filesystemStore.state.items.length > 0;

  const listing = () => (
    <Switch>
      <Match when={viewStore.state.mode === 'tree'}>
        <FileTree />
      </Match>
      <Match when={viewStore.state.mode === 'directory'}>
        <DirectoryView
          items={entries()}
          selectedKey={filesystemStore.state.selectedPath}
          onSelect={(entry) => select(entry.data)}
          onOpen={(entry) => open(entry.data)}
          status={status()}
          partial={partial()}
        />
      </Match>
      <Match when={viewStore.state.mode === 'list'}>
        <FileList />
      </Match>
    </Switch>
  );

  return (
    <div class="files-view">
      <Show when={previewStore.state.path} fallback={listing()}>
        <FilePreview />
      </Show>
    </div>
  );
}
