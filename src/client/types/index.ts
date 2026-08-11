export type EntryType = 'directory' | 'file' | 'symlink' | 'special';

// Global view mode (§8, §45) — shared across all pages.
export type ViewMode = 'list' | 'tree' | 'directory';

// Top-level page shown in the main content region.
export type ActivePage =
  | 'filesystem'
  | 'disks'
  | 'network'
  | 'recent'
  | 'search'
  | 'favorites'
  | 'settings';

// Sort fields/directions (§10), applied on the frontend.
export type SortField = 'name' | 'size' | 'type' | 'modified';
export type SortDirection = 'asc' | 'desc';

// File preview modes (§14, §32, §44). 'unsupported' is shown for files
// outside the MVP format list — never executed or downloaded.
export type PreviewMode = 'text' | 'markdown' | 'pdf' | 'image' | 'unsupported';

export interface GitInfo {
  is_git_repository: boolean;
  repository_root?: string;
  branch?: string;
  working_tree_clean: boolean;
}

export interface FileInfo {
  name: string;
  path: string;
  absolute_path: string;
  type: EntryType;
  size: number;
  modified: string;
  created?: string | null;
  symlink_target?: string;
  children_count?: number | null;
  git?: GitInfo;
}

export interface DirectoryListing {
  items: FileInfo[];
  next_cursor?: string;
  has_more: boolean;
}

export interface SearchResult {
  path: string;
  absolute_path: string;
  name: string;
  type: EntryType;
  size: number;
  modified: string;
  line?: number;
  line_text?: string;
}

export interface RootInfo {
  root: string;
  absolute_root: string;
}

export interface Disk {
  device: string;
  mount_point: string;
  filesystem: string;
  total_bytes: number;
  used_bytes: number;
  available_bytes: number;
  usage_percent: number;
  read_only: boolean;
  removable: boolean;
  // path is the canonical root-relative location when the mount is reachable
  // inside the home filesystem root, "" when it is not (§19). Only navigable
  // mounts ever get a path, so the UI can never route outside the boundary.
  path: string;
}

export interface NetworkInterface {
  name: string;
  mac: string;
  ipv4: string[];
  ipv6: string[];
  up: boolean;
  type: string;
  wireless: boolean;
  ssid?: string;
  connected: boolean;
  signal_dbm: number;
  signal_available: boolean;
}

export interface NetworkConnection {
  type: string;
  address: string;
  status: string;
  peer?: string;
}

export interface BluetoothDevice {
  adapter: string;
  name: string;
  address: string;
  connected: boolean;
}

export interface USBDevice {
  bus: string;
  device: string;
  name: string;
  vendor: string;
}

export interface RecentFile {
  path: string;
  opened_at: string;
  file_type: string;
}

// Favorite is a persisted bookmark. Path uses the application representation
// ("~/..." under the user's home) per plan.md §3, §15.
export interface Favorite {
  id: number;
  path: string;
  name: string;
  file_type: string;
  favorited_at: string;
}

// Settings is the typed application settings model (plan.md §12). Values are
// validated by the server; the client mirrors the backend defaults so the
// stores always carry a complete model even before /api/settings resolves.
export type Settings = {
  show_hidden: boolean;
  default_view: 'list' | 'tree' | 'directory';
  default_search_mode: 'filename' | 'text';
  max_search_results: 50 | 100 | 250 | 500;
};

export interface EventMessage {
  type:
    | 'filesystem.changed'
    | 'disk.changed'
    | 'network.changed'
    | 'usb.changed'
    | 'bluetooth.changed';
  path?: string;
}

export interface ErrorBody {
  code: string;
  message: string;
  path?: string;
}

export interface ErrorResponse {
  error: ErrorBody;
}

export interface HealthResponse {
  status: string;
  database?: string;
  filesystem?: string;
}
