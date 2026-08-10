# Frontend Utilities (`src/client/utils/`)

This directory contains pure utility modules, formatters, path manipulators, and lightweight rendering functions.

---

## Utility Modules

| Module | File | Purpose |
| :--- | :--- | :--- |
| **config** | `config.ts` | Resolves backend API URL (`API_URL`) and WebSocket URL (`WS_URL`) from window location or optional Vite environment overrides (`VITE_API_URL`, `VITE_WS_URL`). |
| **format** | `format.ts` | Shared data formatters: `formatSize` (B, KB, MB, GB, TB), `formatTime` (locale date/time strings), and `formatType` (human-readable entry type string labels). |
| **icons** | `icons.ts` | Returns Unicode glyph icons based on `EntryType` or file extension (`typeIcon`, `fileIcon`). |
| **path** | `path.ts` | Path manipulation utilities: `normalizePath`, `joinPath`, `dirname`, `basename`, and `splitPath` (splits absolute paths into interactive breadcrumb segments). |
| **preview** | `preview.ts` | File extension detector (`detectPreviewMode`) mapping filename extensions to preview modes (`text`, `markdown`, `pdf`, `image`, `unsupported`). |
| **markdown** | `markdown.ts` | Dependency-free, sanitizing Markdown renderer (`renderMarkdown`). Escapes leaf text before block parsing, restricts link protocols (`http`, `https`, `mailto`, relative), and supports headers, code blocks, lists, blockquotes, horizontal rules, and inline emphasis. |
| **delayedClick** | `delayedClick.ts` | Disambiguates single-click row navigation from double-click file opening (`createDelayedOpen`) using a 250ms window. |
