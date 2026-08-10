import { createEffect, Match, Show, Switch } from 'solid-js';
import DirectoryView from '../components/DirectoryView';
import FileList from '../components/FileList';
import FileTree from '../components/FileTree';
import { filesystemStore } from '../stores/filesystem';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { viewStore } from '../stores/view';

// FilesView: the primary file browser (plan.md §7). Loads the current
// navigation path through the filesystem store and renders the global view
// mode (list now, tree/directory from the next step).
export default function FilesView() {
  createEffect(() => {
    void filesystemStore.load(navigationStore.state.path);
  });

  return (
    <div class="files-view">
      <Switch>
        <Match when={viewStore.state.mode === 'tree'}>
          <FileTree />
        </Match>
        <Match when={viewStore.state.mode === 'directory'}>
          <DirectoryView />
        </Match>
        <Match when={viewStore.state.mode === 'list'}>
          <FileList />
        </Match>
      </Switch>
      <Show when={previewStore.state.path}>
        <p class="preview-note">
          Preview: {previewStore.state.path} ({previewStore.state.mode}) — full viewer lands in a
          later step.
        </p>
      </Show>
    </div>
  );
}
