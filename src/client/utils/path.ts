// Root-relative logical filesystem paths (plan.md §33). The frontend only
// deals in these normalized paths; the backend validates them against the
// configured root. Components must not build raw absolute paths.

// normalizePath returns the canonical root-relative form: a leading slash,
// single separators, no trailing slash (except for the root itself).
export function normalizePath(raw: string): string {
  const cleaned = `/${raw}`.replace(/\\/g, '/').replace(/\/+/g, '/');
  if (cleaned.length > 1) {
    return cleaned.replace(/\/$/, '');
  }
  return '/';
}

export function basename(path: string): string {
  const normalized = normalizePath(path);
  if (normalized === '/') {
    return '/';
  }
  return normalized.slice(normalized.lastIndexOf('/') + 1);
}

export function dirname(path: string): string {
  const normalized = normalizePath(path);
  if (normalized === '/') {
    return '/';
  }
  const slash = normalized.lastIndexOf('/');
  return slash <= 0 ? '/' : normalized.slice(0, slash);
}

// A hidden entry is one whose name starts with a dot (plan.md §10). The Hidden
// toggle is a client-side presentation filter only — the server always sends
// hidden entries; views use this to hide them when show_hidden is off.
export function isHiddenName(name: string): boolean {
  return name.startsWith('.');
}

// fromAppPath converts the application-path form used by favorites
// ("~/...", root = "~" — plan.md §3, §14) back to the canonical root-relative
// logical form the navigation layer uses ("/", "/projects/os-browser").
export function fromAppPath(app: string): string {
  const stripped = app.startsWith('~/') ? app.slice(2) : app === '~' ? '' : app;
  return normalizePath(stripped);
}
