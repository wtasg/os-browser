// PDF viewer (plan.md §14): the browser's native PDF viewer renders the file
// served inline (Content-Type: application/pdf) — no custom PDF engine.

export default function PdfViewer(props: { url: string }) {
  return <iframe class="pdf-viewer" src={props.url} title="PDF preview" />;
}
