import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { PreviewMode } from '../types';
import { detectPreviewModeForPath } from '../utils/preview';

// File preview state (§27, §32): open file, detected mode, loaded content.

export interface PreviewState {
  path: string | null;
  mode: PreviewMode | null;
  content: string | null;
  truncated: boolean;
  loading: boolean;
  error: string | null;
}

export interface PreviewStore {
  state: PreviewState;
  open(path: string): Promise<void>;
  close(): void;
}

export function createPreviewStore(client: typeof api = api): PreviewStore {
  const [state, setState] = createStore<PreviewState>({
    path: null,
    mode: null,
    content: null,
    truncated: false,
    loading: false,
    error: null,
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  // open shows the file. Text and markdown previews load their content here;
  // image/pdf previews only need the path (rendered by the view). Supported
  // files that open successfully are recorded in recents (§13); unsupported
  // files show the "Unsupported file type" state and are never fetched or
  // executed (§44).
  async function open(path: string): Promise<void> {
    const mode = detectPreviewModeForPath(path);
    setState({
      path,
      mode,
      content: null,
      truncated: false,
      loading: mode === 'text' || mode === 'markdown',
      error: null,
    });
    if (mode === 'unsupported') {
      return;
    }
    if (mode === 'text' || mode === 'markdown') {
      try {
        const read = await client.fsRead(path);
        setState({ content: read.content, truncated: read.truncated, loading: false });
      } catch (err) {
        setState({ loading: false, error: message(err) });
        return;
      }
    }
    // Best-effort: recording a recent entry must never break the preview
    // (e.g. storage unavailable) — fire-and-forget and swallow the result.
    void client.recentAdd(path, mode).catch(() => undefined);
  }

  function close(): void {
    setState({ path: null, mode: null, content: null, truncated: false, loading: false, error: null });
  }

  return { state, open, close };
}

export const previewStore = createPreviewStore();
