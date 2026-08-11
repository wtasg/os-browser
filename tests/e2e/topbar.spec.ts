import { test, expect } from './fixtures';

// topbar.spec.ts (plan.md §30, §45): the top bar shows the exact element
// ordering Back | Forward | Breadcrumbs | Search | Hidden | List | Tree |
// Directory | Settings | Live — verified by strictly increasing left edges.

test('top bar elements appear in the exact required order', async ({ page }) => {
  await page.goto('/');

  const order = [
    'nav-back',
    'nav-forward',
    'breadcrumbs',
    'global-search',
    'hidden-toggle',
    'view-list',
    'view-tree',
    'view-directory',
    'settings-button',
    'live-indicator',
  ];

  let previousX = -1;
  for (const testid of order) {
    const locator = page.getByTestId(testid);
    await expect(locator).toBeVisible();
    const box = await locator.boundingBox();
    expect(box, `bounding box for ${testid}`).not.toBeNull();
    expect(box!.x, `${testid} should be right of the previous element`).toBeGreaterThan(previousX);
    previousX = box!.x;
  }
});
