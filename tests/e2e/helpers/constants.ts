import { fileURLToPath } from 'node:url';
import { resolve, join } from 'node:path';

// Shared paths & constants for the E2E suite (plan.md §23, §34, §35).
// The backend runs against tests/e2e/test_data/ (project-local, git-ignored)
// and the Vite dev server serves the client on the default ports.

export const repoRoot = resolve(fileURLToPath(new URL('../../..', import.meta.url)));
export const e2eDir = join(repoRoot, 'tests', 'e2e');
export const testDataDir = join(e2eDir, 'test_data');
export const artifactsDir = join(e2eDir, '.artifacts');
export const backendBinary = join(artifactsDir, 'server-e2e');
export const pidsFile = join(artifactsDir, 'pids.json');
export const backendLog = join(artifactsDir, 'server.log');
export const clientLog = join(artifactsDir, 'client.log');

export const BACKEND_URL = 'http://127.0.0.1:25001';
export const CLIENT_URL = 'http://127.0.0.1:25002';

// Readiness timeouts (milliseconds).
export const BACKEND_READY_TIMEOUT = 30_000;
export const CLIENT_READY_TIMEOUT = 30_000;

// Fixture tokens use the test_e2e_ prefix so test-owned state is identifiable
// (§23). Each token is unique so search assertions stay unambiguous.
export const NOTES_FILENAME = 'notes.txt';
export const NOTES_TOKEN = 'test_e2e_notes_token_beta';
export const README_TOKEN = 'test_e2e_grep_token_alpha';
export const README_HEADING = 'Test Heading';
export const HIDDEN_FILE = '.hidden-file';
export const HIDDEN_DIR = '.hidden-directory';
