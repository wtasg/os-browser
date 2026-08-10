import { createSignal } from 'solid-js';
import type { GitInfo } from '../types';
import { normalizePath } from '../utils/path';

// Shared Git indicator cache (plan.md §15, §34). Git info is fetched per
// directory via /api/git/info and cached by path so revisits don't refetch.
// The version signal lets the event layer invalidate entries on
// filesystem.changed: invalidate() deletes the changed path plus every cached
// path sharing ancestry (a change inside a repository can affect the badge of
// the repo directory itself), then bumps the version so mounted GitBadges
// re-read and refetch what was invalidated.

interface GitCache {
  get(path: string): GitInfo | null | undefined;
  set(path: string, info: GitInfo | null): void;
  invalidate(path: string): void;
  version(): number;
}

function createGitCache(): GitCache {
  const cache = new Map<string, GitInfo | null>();
  const [version, setVersion] = createSignal(0);

  function keyFor(path: string): string {
    return normalizePath(path);
  }

  return {
    get(path) {
      const key = keyFor(path);
      return cache.has(key) ? cache.get(key) : undefined;
    },

    set(path, info) {
      cache.set(keyFor(path), info);
    },

    invalidate(path) {
      const target = keyFor(path);
      let changed = false;
      for (const key of [...cache.keys()]) {
        const normalized = keyFor(key);
        if (normalized === target || normalized.startsWith(`${target}/`) || target.startsWith(`${normalized}/`)) {
          cache.delete(key);
          changed = true;
        }
      }
      if (changed) {
        setVersion((v) => v + 1);
      }
    },

    version,
  };
}

export const gitCache = createGitCache();
