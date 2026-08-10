import { createMemo, For, Show } from 'solid-js';

// Generic tree view (plan.md §8, §45): renders a lazily-loaded hierarchy with
// plain branch glyphs and indentation, a caret to expand/collapse, click to
// select, double-click/Enter to open, and basic keyboard navigation. The node
// data type is generic so other domains (disks, network) can reuse it.

export interface TreeNode<D = unknown> {
  key: string;
  label: string;
  icon: string;
  isFolder: boolean;
  expanded: boolean;
  /** null while the children have not been loaded yet. */
  children: TreeNode<D>[] | null;
  loading: boolean;
  error: string | null;
  data: D;
}

export interface TreeViewProps<D = unknown> {
  roots: TreeNode<D>[];
  selectedKey: string | null;
  onToggle(node: TreeNode<D>): void;
  onSelect(node: TreeNode<D>): void;
  onOpen(node: TreeNode<D>): void;
}

interface FlatEntry<D> {
  kind: 'node' | 'info' | 'error';
  node: TreeNode<D> | null;
  depth: number;
  prefix: string;
  connector: string;
  text: string;
}

function flatten<D>(nodes: TreeNode<D>[], depth: number, ancestorLast: boolean[]): FlatEntry<D>[] {
  const out: FlatEntry<D>[] = [];
  for (let i = 0; i < nodes.length; i++) {
    const node = nodes[i];
    const isLast = i === nodes.length - 1;
    const prefix = ancestorLast.map((last) => (last ? '    ' : '│   ')).join('');
    const connector = depth === 0 ? '' : isLast ? '└── ' : '├── ';
    out.push({ kind: 'node', node, depth, prefix, connector, text: node.label });

    if (node.isFolder && node.expanded) {
      if (node.children) {
        out.push(...flatten(node.children, depth + 1, [...ancestorLast, isLast]));
      } else if (node.loading) {
        out.push({
          kind: 'info',
          node: null,
          depth: depth + 1,
          prefix: prefix + (isLast ? '    ' : '│   '),
          connector: '└── ',
          text: 'Loading…',
        });
      } else if (node.error) {
        out.push({
          kind: 'error',
          node: null,
          depth: depth + 1,
          prefix: prefix + (isLast ? '    ' : '│   '),
          connector: '└── ',
          text: node.error,
        });
      }
    }
  }
  return out;
}

export default function TreeView<D>(props: TreeViewProps<D>) {
  let containerRef: HTMLDivElement | undefined;

  const flat = createMemo<FlatEntry<D>[]>(() => flatten(props.roots, 0, []));
  const nodes = createMemo(() => flat().filter((e) => e.kind === 'node'));

  function onKeyDown(event: KeyboardEvent): void {
    const list = nodes();
    if (list.length === 0) {
      return;
    }
    const index = list.findIndex((e) => e.node?.key === props.selectedKey);
    const current = index >= 0 ? list[index].node : null;

    switch (event.key) {
      case 'ArrowDown':
        select(list[Math.min(index < 0 ? 0 : index + 1, list.length - 1)].node);
        break;
      case 'ArrowUp':
        select(list[index < 0 ? list.length - 1 : index - 1].node);
        break;
      case 'ArrowRight':
        if (current && current.isFolder && !current.expanded) {
          props.onToggle(current);
        }
        break;
      case 'ArrowLeft':
        if (current && current.isFolder && current.expanded) {
          props.onToggle(current);
        }
        break;
      case 'Enter':
        if (current) {
          props.onOpen(current);
        }
        break;
      default:
        return;
    }
    event.preventDefault();
  }

  function select(node: TreeNode<D> | null): void {
    if (node) {
      props.onSelect(node);
      containerRef?.focus();
    }
  }

  return (
    <div class="file-tree" ref={containerRef} tabindex="0" onKeyDown={onKeyDown}>
      <For each={flat()}>
        {(entry) => (
          <Show when={entry.node} fallback={<div class="tree-info">{entry.prefix}{entry.connector}{entry.text}</div>}>
            {(node) => (
              <div
                class={node().key === props.selectedKey ? 'tree-row selected' : 'tree-row'}
                onClick={() => select(node())}
                onDblClick={() => props.onOpen(node())}
              >
                <span class="tree-prefix">{entry.prefix}{entry.connector}</span>
                <Show when={node().isFolder} fallback={<span class="tree-caret" />}>
                  <button
                    class="tree-caret"
                    aria-label={node().expanded ? 'Collapse' : 'Expand'}
                    onClick={(event) => {
                      event.stopPropagation();
                      props.onToggle(node());
                    }}
                  >
                    {node().expanded ? '▾' : '▸'}
                  </button>
                </Show>
                <span class="tree-icon">{node().icon}</span>
                <span class="tree-label">{node().label}</span>
              </div>
            )}
          </Show>
        )}
      </For>
    </div>
  );
}
