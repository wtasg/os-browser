import type { PreviewMode } from '../types';
import { basename } from './path';

const IMAGE_EXTENSIONS = new Set([
  'png', 'jpg', 'jpeg', 'gif', 'webp', 'bmp', 'svg', 'avif',
]);

// detectPreviewMode maps a file name to the preview mode (§32). Non-matching
// files fall back to text so any readable file previews safely.
export function detectPreviewMode(name: string): PreviewMode {
  const dot = name.lastIndexOf('.');
  if (dot < 0) {
    return 'text';
  }
  const ext = name.slice(dot + 1).toLowerCase();
  if (ext === 'md' || ext === 'markdown') {
    return 'markdown';
  }
  if (ext === 'pdf') {
    return 'pdf';
  }
  if (IMAGE_EXTENSIONS.has(ext)) {
    return 'image';
  }
  return 'text';
}

export function detectPreviewModeForPath(path: string): PreviewMode {
  return detectPreviewMode(basename(path));
}
