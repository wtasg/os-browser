import type { ChildProcess } from 'node:child_process';
import {
  repoRoot,
  testDataDir,
  backendBinary,
  backendLog,
  clientLog,
  BACKEND_URL,
  CLIENT_URL,
  BACKEND_READY_TIMEOUT,
  CLIENT_READY_TIMEOUT,
} from './helpers/constants';
import { buildTestData } from './helpers/testdata';
import { freePorts, startProcess, httpReady, writePidFile, buildBackend } from './helpers/process';

// Global setup (plan.md §23, §34, §35): build the Go backend, generate the
// isolated test filesystem, start backend + Vite dev server on the default
// ports, and wait for both to be ready before any spec runs. PIDs are written
// to .artifacts/pids.json for global-teardown.

let backend: ChildProcess | undefined;
let client: ChildProcess | undefined;

export default async function globalSetup(): Promise<void> {
  // The backend reads DB credentials from .env in the repo root, so it must
  // run with cwd = repoRoot. FILESYSTEM_ROOT in the environment overrides the
  // .env value (config.go lookup prefers the real environment).
  const env = { FILESYSTEM_ROOT: testDataDir };

  await freePorts([25001, 25002]);
  await buildTestData();
  buildBackend(backendBinary, repoRoot);

  backend = startProcess(backendBinary, [], repoRoot, env, backendLog);
  backend.on('exit', (code) => {
    if (code !== 0 && backend) {
      console.error(`backend exited early with code ${code}; see ${backendLog}`);
    }
  });

  client = startProcess('npx', ['vite', '--host', '127.0.0.1', '--port', '25002', '--strictPort'], repoRoot, {}, clientLog);
  client.on('exit', (code) => {
    if (code !== 0 && client) {
      console.error(`vite exited early with code ${code}; see ${clientLog}`);
    }
  });

  try {
    await httpReady(`${BACKEND_URL}/api/health`, BACKEND_READY_TIMEOUT);
    await httpReady(CLIENT_URL, CLIENT_READY_TIMEOUT);
  } catch (err) {
    await teardown();
    throw err;
  }

  writePidFile(backend, client);
  console.log(`E2E server ready: backend ${BACKEND_URL} (root: ${testDataDir}), client ${CLIENT_URL}`);
}

async function teardown(): Promise<void> {
  for (const proc of [client, backend]) {
    if (proc && proc.pid) {
      try {
        process.kill(proc.pid, 'SIGTERM');
      } catch {
        // already gone
      }
    }
  }
  await new Promise((r) => setTimeout(r, 1_000));
  for (const proc of [client, backend]) {
    if (proc && proc.pid) {
      try {
        process.kill(proc.pid, 'SIGKILL');
      } catch {
        // already gone
      }
    }
  }
}
