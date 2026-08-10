// Image viewer (plan.md §14): plain <img> for png/jpg/jpeg/gif/webp/bmp/avif
// and SVG. SVG is deliberately loaded as an <img> — the browser treats it as
// a non-interactive, script-disabled image context, and the /api/filesystem/
// raw response additionally carries a default-src 'none' CSP, so neither
// scripts nor external resources can execute (§14 "SVG should be treated
// carefully").

export default function ImageViewer(props: { url: string }) {
  return <img class="image-viewer" src={props.url} alt="Image preview" />;
}
