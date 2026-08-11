import { spawn, spawnSync, type ChildProcess } from 'node:child_process';
import { createWriteStream, mkdirSync, readFileSync, writeFileSync, rmSync } from 'node:fs';
import { createConnection } from 'node:net';
import type { Readable } from 'node:stream';
import { artifactsDir, pidsFile } from './constants';

// Process lifecycle helpers for the E2E harness: port checks, spawning the
// backend + Vite dev server with logs piped to .artifacts/, readiness polling,
// and pid-file based teardown (plan.md §23, §34).

export interface PidFile {
  backend: number;
  client: number;
}

function isPortBusy(port: number): Promise<boolean> {
  return new Promise((resolve) => {
    const socket = createConnection({ host: '127.0.0.1', port });
    socket.once('connect', () => {
      socket.destroy();
      resolve(true);
    });
    socket.once('error', () => resolve(false));
  });
}

async function waitForPortFree(port: number, timeoutMs: number): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (!(await isPortBusy(port))) {
      return;
    }
    await new Promise((r) => setTimeout(r, 500));
  }
  throw new Error(`port ${port} is still in use after ${timeoutMs}ms`);
}

// freePorts mirrors scripts/run.sh: kill whatever holds the given ports so the
// E2E processes are the ones we actually test against.
export async function freePorts(ports: number[]): Promise<void> {
  for (const port of ports) {
    if (await isPortBusy(port)) {
      spawnSync('fuser', ['-k', `${port}/tcp`], { stdio: 'ignore' });
      await waitForPortFree(port, 10_000);
    }
  }
}

// start spawns a process, piping its stdout/stderr into a log file under
// .artifacts/ so failures leave a trail.
export function startProcess(
  command: string,
  args: string[],
  cwd: string,
  env: Record<string, string>,
  logFile: string,
): ChildProcess {
  mkdirSync(artifactsDir, { recursive: true });
  const stream = createWriteStream(logFile, { flags: 'a' });
  const proc = spawn(command, args, {
    cwd,
    env: { ...process.env, ...env },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  if (proc.stdout) {
    (proc.stdout as Readable).pipe(stream, { end: false });
  }
  if (proc.stderr) {
    (proc.stderr as Readable).pipe(stream, { end: false });
  }
  return proc;
}

export async function httpReady(url: string, timeoutMs: number): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const res = await fetch(url);
      if (res.ok) {
        return;
      }
    } catch {
      // not up yet
    }
    await new Promise((r) => setTimeout(r, 250));
  }
  throw new Error(`endpoint ${url} not ready within ${timeoutMs}ms`);
}

export function writePidFile(backend: ChildProcess, client: ChildProcess): void {
  mkdirSync(artifactsDir, { recursive: true });
  const pidFile: PidFile = { backend: backend.pid!, client: client.pid! };
  writeFileSync(pidsFile, JSON.stringify(pidFile, null, 2));
}

export function readPidFile(): PidFile | null {
  try {
    return JSON.parse(readFileSync(pidsFile, 'utf8')) as PidFile;
  } catch {
    return null;
  }
}

export async function shutdown(pidFile: PidFile | null): Promise<void> {
  if (!pidFile) {
    return;
  }
  const { backend, client } = pidFile;
  for (const pid of [client, backend]) {
    try {
      process.kill(pid, 'SIGTERM');
    } catch {
      // already gone
    }
  }
  await new Promise((r) => setTimeout(r, 2_000));
  for (const pid of [client, backend]) {
    try {
      process.kill(pid, 0);
      process.kill(pid, 'SIGKILL');
    } catch {
      // already gone
    }
  }
  try {
    rmSync(pidsFile, { force: true });
  } catch {
    // best effort
  }
}

// buildBackend compiles the Go server to tests/e2e/.artifacts/.
export function buildBackend(binary: string, cwd: string): void {
  const result = spawnSync('go', ['build', '-o', binary, './src/server/cmd/server'], {
    cwd,
    stdio: 'inherit',
  });
  if (result.status !== 0) {
    throw new Error(`go build failed (exit ${result.status})`);
  }
}
