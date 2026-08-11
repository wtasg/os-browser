import { API_BASE_URL } from '../utils/config';
import type {
  BluetoothDevice,
  DirectoryListing,
  Disk,
  ErrorResponse,
  Favorite,
  FileInfo,
  GitInfo,
  HealthResponse,
  NetworkConnection,
  NetworkInterface,
  RecentFile,
  RootInfo,
  SearchResult,
  Settings,
  USBDevice,
} from '../types';

// ApiError carries the unified {error:{code,message,path}} envelope from the
// backend (plan.md §30). The stack getter is suppressed so the surfaced text
// is always the readable backend message, never an internal stack trace.
export class ApiError extends Error {
  readonly code: string;
  readonly path?: string;
  readonly status: number;

  constructor(status: number, body: ErrorResponse) {
    super(body.error.message);
    this.name = 'ApiError';
    this.code = body.error.code;
    this.path = body.error.path;
    this.status = status;
  }

  override get stack(): string | undefined {
    return this.message;
  }
}

export interface FileReadResponse {
  path: string;
  size: number;
  truncated: boolean;
  content: string;
}

// The backend wraps search results in a {"results": [...]} envelope.
interface SearchResponse {
  results: SearchResult[];
}

export interface Pagination {
  pageSize?: number;
  cursor?: string;
}

export interface ApiClient {
  health(): Promise<HealthResponse>;
  fsRoot(): Promise<RootInfo>;
  fsList(path: string, opts?: Pagination): Promise<DirectoryListing>;
  fsStat(path: string): Promise<FileInfo>;
  fsRead(path: string): Promise<FileReadResponse>;
  fsSearch(params: { query: string; root?: string; maxResults?: number }): Promise<SearchResult[]>;
  fsTextSearch(params: { query: string; root?: string; maxResults?: number }): Promise<SearchResult[]>;
  disks(): Promise<Disk[]>;
  networkInterfaces(): Promise<NetworkInterface[]>;
  networkConnections(): Promise<NetworkConnection[]>;
  networkBluetooth(): Promise<BluetoothDevice[]>;
  networkUsb(): Promise<USBDevice[]>;
  gitInfo(path: string): Promise<GitInfo | null>;
  // fileUrl returns the absolute URL for a file's raw bytes (native PDF
  // viewer, image/SVG tags) via the read-only /api/filesystem/raw endpoint.
  fileUrl(path: string): string;
  recentList(limit?: number): Promise<RecentFile[]>;
  recentAdd(path: string, fileType?: string): Promise<RecentFile[]>;
  settingsGet(): Promise<Settings>;
  settingsPut(settings: Settings): Promise<Settings>;
  favoritesList(): Promise<Favorite[]>;
  favoritesAdd(input: { path: string; name: string; file_type: string }): Promise<Favorite>;
  favoritesDelete(id: number): Promise<Favorite[]>;

  // Low-level helpers, used by the endpoints above and available for
  // mock-friendly callers that need a bespoke request.
  getJSON<T>(path: string): Promise<T>;
  postJSON<T>(path: string, body?: unknown): Promise<T>;
  putJSON<T>(path: string, body?: unknown): Promise<T>;
}

// wirePath converts a canonical root-relative logical path ("/plans", "/")
// to the form the backend accepts on the wire: no leading slash, with the
// root represented by an empty string (plan.md §33, step 03). The backend
// resolver rejects leading slashes by design, so this conversion happens
// exactly once, at the API boundary.
function wirePath(path: string): string {
  if (path === '/' || path === '') {
    return '';
  }
  return path.replace(/^\/+/, '');
}

// appPath converts a canonical logical path to the application-path form
// ("~/...", root = "~") used by favorites (plan.md §3, §14). Exported so
// stores can derive the wire form without reaching into URL plumbing.
export function appPath(path: string): string {
  const wired = wirePath(path);
  return wired === '' ? '~' : `~/${wired}`;
}

function buildQuery(params: Record<string, string | number | undefined>): string {
  const q = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      q.set(key, String(value));
    }
  }
  const s = q.toString();
  return s ? `?${s}` : '';
}

// createApi returns a typed client bound to a specific base URL, so tests can
// point it at any backend (httptest, mock server) without code changes.
export function createApi(baseUrl: string): ApiClient {
  const root = baseUrl.replace(/\/+$/, '');

  async function getJSON<T>(path: string): Promise<T> {
    return request<T>(root, path, { method: 'GET' });
  }

  async function postJSON<T>(path: string, body?: unknown): Promise<T> {
    return request<T>(root, path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  }

  async function putJSON<T>(path: string, body?: unknown): Promise<T> {
    return request<T>(root, path, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  }

  return {
    getJSON,
    postJSON,
    putJSON,

    health: () => getJSON<HealthResponse>('/api/health'),

    fsRoot: () => getJSON<RootInfo>('/api/filesystem/root'),

    fsList: (path, opts) =>
      postJSON<DirectoryListing>('/api/filesystem/list', {
        path: wirePath(path),
        page_size: opts?.pageSize,
        cursor: opts?.cursor,
      }),

    fsStat: (path) =>
      getJSON<FileInfo>(`/api/filesystem/stat${buildQuery({ path: wirePath(path) })}`),

    fsRead: (path) =>
      getJSON<FileReadResponse>(`/api/filesystem/read${buildQuery({ path: wirePath(path) })}`),

    fsSearch: async (params) =>
      (await postJSON<SearchResponse>('/api/filesystem/search', {
        query: params.query,
        root: wirePath(params.root ?? ''),
        max_results: params.maxResults,
      })).results,

    fsTextSearch: async (params) =>
      (await postJSON<SearchResponse>('/api/filesystem/text-search', {
        query: params.query,
        root: wirePath(params.root ?? ''),
        max_results: params.maxResults,
      })).results,

    disks: () => getJSON<Disk[]>('/api/disks'),

    networkInterfaces: () => getJSON<NetworkInterface[]>('/api/network/interfaces'),

    networkConnections: () => getJSON<NetworkConnection[]>('/api/network/connections'),

    networkBluetooth: () => getJSON<BluetoothDevice[]>('/api/network/bluetooth'),

    networkUsb: () => getJSON<USBDevice[]>('/api/network/usb'),

    gitInfo: (path) =>
      getJSON<GitInfo | null>(`/api/git/info${buildQuery({ path: wirePath(path) })}`),

    fileUrl: (path) =>
      `${root}/api/filesystem/raw${buildQuery({ path: wirePath(path) })}`,

    recentList: (limit) => getJSON<RecentFile[]>(`/api/recent${buildQuery({ limit })}`),

    recentAdd: (path, fileType) =>
      postJSON<RecentFile[]>('/api/recent', { path: wirePath(path), file_type: fileType }),

    settingsGet: () => getJSON<Settings>('/api/settings'),

    settingsPut: (settings) => putJSON<Settings>('/api/settings', settings),

    favoritesList: () => getJSON<Favorite[]>('/api/favorites'),

    // Favorites keep the "~/" application path form on the wire (plan.md §3,
    // §14): the caller supplies an app path and it is passed through untouched
    // (never run through the query-parameter wirePath helper).
    favoritesAdd: (input) =>
      postJSON<Favorite>('/api/favorites', {
        path: input.path,
        name: input.name,
        file_type: input.file_type,
      }),

    favoritesDelete: (id) =>
      request<Favorite[]>(root, '/api/favorites', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id }),
      }),
  };
}

async function request<T>(root: string, path: string, init: RequestInit): Promise<T> {
  const res = await fetch(`${root}${path}`, {
    headers: { Accept: 'application/json' },
    ...init,
  });
  const text = await res.text();
  if (!res.ok) {
    let body: ErrorResponse = { error: { code: 'internal', message: `HTTP ${res.status}` } };
    try {
      body = JSON.parse(text) as ErrorResponse;
    } catch {
      // keep the fallback envelope for non-JSON failures
    }
    throw new ApiError(res.status, body);
  }
  return JSON.parse(text) as T;
}

// Default client bound to the configured backend origin (plan.md §28).
export const api = createApi(API_BASE_URL);
