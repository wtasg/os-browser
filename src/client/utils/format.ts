import type { EntryType } from '../types';

// Small formatting helpers shared by shell and listing components (step 21).

export function formatSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) {
    return '0 B';
  }
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let n = bytes;
  let unit = 0;
  while (n >= 1024 && unit < units.length - 1) {
    n /= 1024;
    unit += 1;
  }
  const value = unit === 0 || n >= 100 ? Math.round(n) : n.toFixed(1);
  return `${value} ${units[unit]}`;
}

export function formatTime(iso: string): string {
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? iso : date.toLocaleString();
}

const TYPE_LABELS: Record<EntryType, string> = {
  directory: 'Directory',
  file: 'File',
  symlink: 'Symbolic link',
  special: 'Special',
};

export function formatType(type: EntryType): string {
  return TYPE_LABELS[type] ?? type;
}
