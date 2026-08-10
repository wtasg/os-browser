import { API_BASE_URL } from '../utils/config';
import type {
  BluetoothDevice,
  DirectoryListing,
  Disk,
  ErrorResponse,
  FileInfo,
  GitInfo,
  HealthResponse,
  NetworkConnection,
  NetworkInterface,
  RecentFile,
  RootInfo,
  SearchResult,
  USBDevice,
} from '../types';

// ApiError carries the unified {error:{code,message,path}} body from the
// backend so views can react to structured failures instead of raw statuses.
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
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    headers: { Accept: 'application/json' },
    ...init,
  });
  const text = await res.text();
  if (!res.ok) {
    let body: ErrorResponse = { error: { code: 'internal', message: `HTTP ${res.status}` } };
    try {
      body = JSON.parse(text) as ErrorResponse;
    } catch {
      // keep the fallback error body for non-JSON failures
    }
    throw new ApiError(res.status, body);
  }
  return JSON.parse(text) as T;
}

function query(params: Record<string, string | number | undefined>): string {
  const q = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      q.set(key, String(value));
    }
  }
  const s = q.toString();
  return s ? `?${s}` : '';
}

export const api = {
  health: () => request<HealthResponse>('/api/health'),

  root: () => request<RootInfo>('/api/filesystem/root'),

  list: (path: string, opts?: { pageSize?: number; cursor?: string }) =>
    request<DirectoryListing>(
      `/api/filesystem/list${query({ path, page_size: opts?.pageSize, cursor: opts?.cursor })}`,
    ),

  stat: (path: string) => request<FileInfo>(`/api/filesystem/stat${query({ path })}`),

  read: (path: string) => request<{ path: string; size: number; truncated: boolean; content: string }>(
    `/api/filesystem/read${query({ path })}`,
  ),

  search: (params: { query: string; root?: string; maxResults?: number }) =>
    request<SearchResult[]>(`/api/filesystem/search${query(params)}`),

  textSearch: (params: { query: string; root?: string; maxResults?: number }) =>
    request<SearchResult[]>(`/api/filesystem/text-search${query(params)}`),

  disks: () => request<Disk[]>('/api/disks'),

  networkInterfaces: () => request<NetworkInterface[]>('/api/network/interfaces'),

  networkConnections: () => request<NetworkConnection[]>('/api/network/connections'),

  bluetooth: () => request<BluetoothDevice[]>('/api/network/bluetooth'),

  usb: () => request<USBDevice[]>('/api/network/usb'),

  gitInfo: (path: string) => request<GitInfo | null>(`/api/git/info${query({ path })}`),

  recent: (limit?: number) => request<RecentFile[]>(`/api/recent${query({ limit })}`),

  recentAdd: (path: string, fileType?: string) =>
    request<RecentFile[]>(`/api/recent`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path, file_type: fileType }),
    }),
};
