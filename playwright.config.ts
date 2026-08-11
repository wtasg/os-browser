import { defineConfig, devices } from '@playwright/test';

// Playwright E2E configuration (plan.md §22, §34, §23).
//
// The suite runs against an isolated backend + Vite dev server started by
// global-setup.ts and torn down by global-teardown.ts. The backend is rooted
// at tests/e2e/test_data/ via FILESYSTEM_ROOT and uses the default ports
// 25001/25002; all tests share the single server, so parallelism is disabled.
export default defineConfig({
  testDir: './tests/e2e',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  globalSetup: './tests/e2e/global-setup.ts',
  globalTeardown: './tests/e2e/global-teardown.ts',
  timeout: 60_000,
  expect: {
    timeout: 10_000,
  },
  reporter: [['list']],
  use: {
    baseURL: 'http://127.0.0.1:25002',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
});
