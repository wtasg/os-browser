import { createEffect, createSignal, Show } from 'solid-js';
import { api } from '../services/api';
import { gitCache } from '../services/gitCache';
import type { GitInfo } from '../types';

// Lazy Git indicator (plan.md §15, §34). Git info is fetched per directory
// via /api/git/info only when the badge is rendered, never while the listing
// is being built, and cached in the shared gitCache so revisits don't refetch.
// The badge subscribes to the cache version; when the event layer invalidates
// its path on filesystem.changed it refetches, so live edits update the badge.

export default function GitBadge(props: { path: string }) {
  const [info, setInfo] = createSignal<GitInfo | null | undefined>(gitCache.get(props.path));

  createEffect(() => {
    gitCache.version();
    const cached = gitCache.get(props.path);
    if (cached !== undefined) {
      setInfo(cached);
      return;
    }
    setInfo(undefined);
    void (async () => {
      let git: GitInfo | null = null;
      try {
        const result = await api.gitInfo(props.path);
        git = result ?? null;
      } catch {
        git = null;
      }
      gitCache.set(props.path, git);
      setInfo(git);
    })();
  });

  return (
    <Show when={info()}>
      {(git) => (
        <Show when={git().is_git_repository}>
          <span class="git-badge">
            <span class="git-tag">[git]</span>
            <Show when={git().branch}>
              {(branch) => (
                <span class="git-tag">
                  [{branch()} • {git().working_tree_clean ? 'clean' : 'changes'}]
                </span>
              )}
            </Show>
          </span>
        </Show>
      )}
    </Show>
  );
}
