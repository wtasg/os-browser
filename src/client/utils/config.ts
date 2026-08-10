// Configurable backend base URLs (plan.md §28).
//
// Read from Vite env with development defaults matching .env's
// SERVER_HOST/SERVER_PORT. Components never hard-code the backend origin;
// import these constants instead.

const DEFAULT_API_URL = 'http://localhost:25001';

// Vite replaces import.meta.env at build time. Guard the access so this
// module also works outside a Vite context (tests, SSR).
const metaEnv: Record<string, string | undefined> =
  typeof import.meta !== 'undefined' && typeof import.meta.env === 'object' && import.meta.env !== null
    ? (import.meta.env as Record<string, string | undefined>)
    : {};

function env(name: string, fallback: string): string {
  const raw = metaEnv[name];
  return typeof raw === 'string' && raw.trim() !== '' ? raw : fallback;
}

export const API_BASE_URL = env('VITE_API_URL', DEFAULT_API_URL).replace(/\/+$/, '');

export const WS_URL = (() => {
  const raw = env('VITE_WS_URL', '');
  if (raw) {
    return raw;
  }
  return API_BASE_URL.replace(/^http/, 'ws') + '/ws';
})();
