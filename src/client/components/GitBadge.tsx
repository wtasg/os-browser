import { createSignal, onMount, Show } from 'solid-js';
import { api } from '../services/api';
import type { GitInfo } from '../types';

// Lazy Git indicator (plan.md §15, §34). Git info is fetched per directory
// via /api/git/info only when the badge is rendered, never while the listing
// is being built, and results are cached by path so revisits don't refetch.

const cache = new Map<string, GitInfo | null>();

export default function GitBadge(props: { path: string }) {
  const [info, setInfo] = createSignal<GitInfo | null | undefined>(cache.get(props.path));

  onMount(async () => {
    if (cache.has(props.path)) {
      setInfo(cache.get(props.path) ?? null);
      return;
    }
    let git: GitInfo | null = null;
    try {
      const result = await api.gitInfo(props.path);
      git = result ?? null;
    } catch {
      git = null;
    }
    cache.set(props.path, git);
    setInfo(git);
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
