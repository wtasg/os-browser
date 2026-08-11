import { createMemo, onMount } from 'solid-js';
import { detailsStore } from '../stores/details';
import { filesystemStore } from '../stores/filesystem';
import { navigationStore } from '../stores/navigation';
import { previewStore } from '../stores/preview';
import { settingsStore } from '../stores/settings';
import { treeStore } from '../stores/tree';
import { typeIcon } from '../utils/icons';
import { isHiddenName } from '../utils/path';
import type { FileInfo } from '../types';
import TreeView, { type TreeNode } from './TreeView';

// FileTree: filesystem view of the tree mode (plan.md §8). The whole tree is
// never loaded eagerly — each directory fetches its children only when first
// expanded (treeStore). The tree is rooted at the home root ("Home") and stops
// there. Selecting/openning mirrors the list view: select → details panel,
// directory open → navigation, file open → preview. Hidden entries are dropped
// client-side when the toggle is off (§10); the root node itself always shows.

const ROOT_ITEM: FileInfo = {
  name: 'Home',
  path: '/',
  absolute_path: '',
  type: 'directory',
  size: 0,
  modified: '',
};

function childNode(
  item: FileInfo,
  expanded: Record<string, boolean>,
  loaded: Record<string, boolean>,
  loading: Record<string, boolean>,
  errors: Record<string, string | undefined>,
  showHidden: boolean,
): TreeNode<FileInfo> {
  const isFolder = item.type === 'directory';
  const path = item.path;
  const isExpanded = !!expanded[path];
  return {
    key: path,
    label: item.name,
    icon: typeIcon(item.type),
    isFolder,
    expanded: isExpanded,
    loading: !!loading[path],
    error: errors[path] ?? null,
    children:
      isFolder && isExpanded
        ? childrenOf(path, expanded, loaded, loading, errors, showHidden)
        : null,
    data: item,
  };
}

function childrenOf(
  path: string,
  expanded: Record<string, boolean>,
  loaded: Record<string, boolean>,
  loading: Record<string, boolean>,
  errors: Record<string, string | undefined>,
  showHidden: boolean,
): TreeNode<FileInfo>[] | null {
  if (!loaded[path]) {
    return null;
  }
  return (treeStore.state.children[path] ?? [])
    .filter((item) => showHidden || !isHiddenName(item.name))
    .map((item) => childNode(item, expanded, loaded, loading, errors, showHidden));
}

export default function FileTree() {
  onMount(() => {
    void treeStore.loadRoot();
  });

  const roots = createMemo<TreeNode<FileInfo>[]>(() => {
    const { expanded, loaded, loading, errors } = treeStore.state;
    const showHidden = settingsStore.state.settings.show_hidden;
    const home: TreeNode<FileInfo> = {
      key: '/',
      label: 'Home',
      icon: '⌂',
      isFolder: true,
      expanded: true,
      loading: treeStore.state.rootLoading,
      error: treeStore.state.rootError,
      children: treeStore.state.rootLoaded
        ? childrenOf('/', expanded, loaded, loading, errors, showHidden)
        : null,
      data: ROOT_ITEM,
    };
    return [home];
  });

  function toggle(node: TreeNode<FileInfo>): void {
    void treeStore.toggle(node.data.path);
  }

  function select(node: TreeNode<FileInfo>): void {
    filesystemStore.select(node.data.path);
    detailsStore.openDetails(node.data);
  }

  function open(node: TreeNode<FileInfo>): void {
    if (node.data.type === 'directory') {
      navigationStore.openPath(node.data.path);
    } else {
      void previewStore.open(node.data.path);
    }
  }

  return <TreeView roots={roots()} selectedKey={filesystemStore.state.selectedPath} onToggle={toggle} onSelect={select} onOpen={open} />;
}
