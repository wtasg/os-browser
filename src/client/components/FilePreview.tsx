import { Match, Show, Switch } from 'solid-js';
import { api } from '../services/api';
import { previewStore } from '../stores/preview';
import { basename } from '../utils/path';
import ImageViewer from './preview/ImageViewer';
import MarkdownViewer from './preview/MarkdownViewer';
import PdfViewer from './preview/PdfViewer';
import TextViewer from './preview/TextViewer';

// FilePreview dispatches an opened file to the right viewer by its detected
// mode (plan.md §44). Unsupported types show a clean message and are never
// fetched, executed, or downloaded. Text/markdown content arrives from the
// store; pdf/image/svg render natively from the raw bytes endpoint URL.

export default function FilePreview() {
  const path = () => previewStore.state.path;

  return (
    <div class="file-preview" data-testid="file-viewer">
      <div class="preview-header">
        <button
          class="preview-close-btn"
          data-testid="file-viewer-close"
          onClick={previewStore.close}
          aria-label="Close preview"
          title="Close preview"
        >
          ×
        </button>
        <strong class="preview-filename">{path() ? basename(path()!) : ''}</strong>
        <span class="preview-mode">{previewStore.state.mode}</span>
      </div>

      <Show when={previewStore.state.loading}>
        <p class="state-info">Loading…</p>
      </Show>
      <Show when={previewStore.state.error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>

      <Show when={!previewStore.state.loading && !previewStore.state.error}>
        <Switch>
          <Match when={previewStore.state.mode === 'text'}>
            <TextViewer
              content={previewStore.state.content ?? ''}
              truncated={previewStore.state.truncated}
            />
          </Match>
          <Match when={previewStore.state.mode === 'markdown'}>
            <MarkdownViewer
              content={previewStore.state.content ?? ''}
              truncated={previewStore.state.truncated}
            />
          </Match>
          <Match when={previewStore.state.mode === 'pdf'}>
            <PdfViewer url={api.fileUrl(path()!)} />
          </Match>
          <Match when={previewStore.state.mode === 'image'}>
            <ImageViewer url={api.fileUrl(path()!)} />
          </Match>
          <Match when={previewStore.state.mode === 'unsupported'}>
            <p class="state-info unsupported-note">Unsupported file type</p>
          </Match>
        </Switch>
      </Show>
    </div>
  );
}
