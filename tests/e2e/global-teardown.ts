import { readPidFile, shutdown } from './helpers/process';

// Global teardown (plan.md §23, §34): stop the backend and Vite dev server
// started in global-setup, reading their PIDs from .artifacts/pids.json.

export default async function globalTeardown(): Promise<void> {
  const pidFile = readPidFile();
  await shutdown(pidFile);
  console.log('E2E servers stopped');
}
