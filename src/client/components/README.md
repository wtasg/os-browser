# Frontend Components (`src/client/components/`)

This directory contains modular SolidJS UI components and preview viewers.

---

## Component Specification

| Component | File | Responsibilities |
| :--- | :--- | :--- |
| **Sidebar** | `Sidebar.tsx` | Left-hand navigation sidebar; supports expanded and icon-only collapsed states. |
| **NavigationBar** | `NavigationBar.tsx` | Top header containing back/forward navigation buttons, breadcrumbs, view selector, search trigger, and WebSocket connection status indicator. |
| **Breadcrumbs** | `Breadcrumbs.tsx` | Interactive path trail enabling direct navigation to any parent directory segment. |
| **ViewSelector** | `ViewSelector.tsx` | Mode selector buttons switching filesystem view modes (`List`, `Tree`, `Directory`). |
| **DetailsPanel** | `DetailsPanel.tsx` | Selection sidebar rendering file/directory metadata (Name, Path, Type, Size, Modified, Created, Git status, direct child count). |
| **FileList** | `FileList.tsx` | Table layout for file listings with sorting headers (Name, Size, Modified), selection highlights, and "Load More" pagination. |
| **FileTree** | `FileTree.tsx` | Hierarchical tree view displaying lazy-expanding directories with ASCII branch connectors. |
| **DirectoryView** | `DirectoryView.tsx` | Icon grid layout presenting directory contents as cards. |
| **FilePreview** | `FilePreview.tsx` | Viewer dispatcher routing opened files by extension to appropriate file preview modules. |
| **GitBadge** | `GitBadge.tsx` | Displays Git branch and dirty/clean status (`[git] [<branch> • clean\|changes]`) using cached status. |
| **ConnectionIndicator** | `ConnectionIndicator.tsx` | Renders a subtle colored status dot (`connected`, `reconnecting`, `offline`, `connecting`) reflecting WebSocket health. |
| **SearchBar** | `SearchBar.tsx` | Search toolbar providing mode toggling (Text vs Filename) and scope selection (All files vs Current folder). |

---

## File Preview Viewers (`components/preview/`)

- **`TextViewer.tsx`**: Renders plain text files in a `<pre>` element with a 1 MiB truncation warning if content is capped.
- **`MarkdownViewer.tsx`**: Renders Markdown documents with a toolbar supporting **Source**, **Rendered** (using safe HTML sanitization), and **Split** side-by-side views.
- **`PdfViewer.tsx`**: Embeds an `<iframe>` pointing to `/api/filesystem/raw` for native browser PDF rendering.
- **`ImageViewer.tsx`**: Renders PNG, JPEG, GIF, WebP, BMP, AVIF, and SVG images via `<img>` tags pointing to `/api/filesystem/raw`.
