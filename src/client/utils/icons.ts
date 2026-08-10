import type { EntryType } from '../types';

// Shared type glyphs for the file views (plan.md §8). Kept in one place so
// list, tree, and grid render identical icons.

const TYPE_ICONS: Record<EntryType, string> = {
  directory: '▣',
  file: '▤',
  symlink: '⇢',
  special: '◇',
};

export function typeIcon(type: EntryType): string {
  return TYPE_ICONS[type];
}
