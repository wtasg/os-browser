import type { PreviewMode } from '../types';
import { basename } from './path';

// Image extensions rendered through the same safe <img> path as the MVP list
// (png/jpg/jpeg/svg per plan.md §14). The extras (gif/webp/bmp/avif) were
// already supported before the preview step and share the identical renderer,
// so removing them would be a pure regression.
const IMAGE_EXTENSIONS = new Set([
  'png', 'jpg', 'jpeg', 'gif', 'webp', 'bmp', 'svg', 'avif',
]);

const TEXT_EXTENSIONS = new Set(['txt']);
const MARKDOWN_EXTENSIONS = new Set(['md', 'markdown']);

// detectPreviewMode maps a file name to the preview mode (§14, §32, §44).
// Anything outside the supported MVP set is 'unsupported' so the UI can show
// a clean message instead of attempting a raw-text dump of arbitrary bytes.
export function detectPreviewMode(name: string): PreviewMode {
  const dot = name.lastIndexOf('.');
  if (dot < 0) {
    return 'unsupported';
  }
  const ext = name.slice(dot + 1).toLowerCase();
  if (TEXT_EXTENSIONS.has(ext)) {
    return 'text';
  }
  if (MARKDOWN_EXTENSIONS.has(ext)) {
    return 'markdown';
  }
  if (ext === 'pdf') {
    return 'pdf';
  }
  if (IMAGE_EXTENSIONS.has(ext)) {
    return 'image';
  }
  return 'unsupported';
}

export function detectPreviewModeForPath(path: string): PreviewMode {
  return detectPreviewMode(basename(path));
}
