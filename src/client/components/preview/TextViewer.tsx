import { Show } from 'solid-js';

// Text viewer (plan.md §14): the bounded content fetched via fsRead renders
// verbatim in <pre>; a truncation note explains when the file was cut short
// (§32: previews read only the first configurable portion of a large file).

export default function TextViewer(props: { content: string; truncated: boolean }) {
  return (
    <div class="text-viewer">
      <pre>{props.content}</pre>
      <Show when={props.truncated}>
        <p class="truncation-note">File is large — showing the first portion only (§32).</p>
      </Show>
    </div>
  );
}
