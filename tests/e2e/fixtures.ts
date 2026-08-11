import { test as base, expect } from '@playwright/test';

// Console & page-error diagnostics fixture (plan.md §32).
//
// An auto fixture on every test registers page.on('console') and
// page.on('pageerror'). Unexpected console errors (error level) and any uncaught
// page error are collected, attached to the test output, and fail the test —
// so silent frontend failures become visible. Expected messages are ignored:
// the missing-favorite existence check (§19) deliberately stats absent paths,
// so those 404 resource-load console errors are allowed. The markdown spec's
// repeated mode-switching regression relies on this to prove no blank render
// or console errors.

type Diagnostics = string[];

export const test = base.extend<{ diagnostics: Diagnostics }>({
  diagnostics: [
    async ({ page }, use, testInfo) => {
      const errors: string[] = [];
      let statRequests = 0;

      // createFavoriteStatus stats each favorite to detect missing entries
      // (§19). A 404 there is the designed detection path, and the browser
      // logs it as a console error — expected, not an app failure. Track issued
      // stat requests so that only those 404 console errors are allowed.
      page.on('request', (req) => {
        if (req.url().includes('/api/filesystem/stat')) {
          statRequests++;
        }
      });
      page.on('console', (msg) => {
        if (msg.type() !== 'error') {
          return;
        }
        const text = msg.text();
        const expectedStat404 =
          statRequests > 0 && text.includes('Failed to load resource') && text.includes('404');
        if (!expectedStat404) {
          errors.push(`[console.error] ${text}`);
        }
      });
      page.on('pageerror', (err) => {
        errors.push(`[pageerror] ${err.message}`);
      });
      await use(errors);
      if (errors.length > 0) {
        await testInfo.attach('browser-diagnostics', {
          body: errors.join('\n'),
          contentType: 'text/plain',
        });
        expect(errors, 'unexpected browser console/page errors').toEqual([]);
      }
    },
    { auto: true },
  ],
});

export { expect };
