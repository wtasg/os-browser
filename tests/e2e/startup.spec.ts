import { test, expect } from './fixtures';

// startup.spec.ts (plan.md §24.1): the page shell renders cleanly — title,
// header/top bar, and sidebar sections all present.

test('page title, header, sidebar, and top bar render', async ({ page }) => {
  await page.goto('/');

  await expect(page).toHaveTitle('os-browser');

  // Top bar (header) controls.
  await expect(page.getByTestId('nav-back')).toBeVisible();
  await expect(page.getByTestId('nav-forward')).toBeVisible();
  await expect(page.getByTestId('global-search')).toBeVisible();
  await expect(page.getByTestId('hidden-toggle')).toBeVisible();
  await expect(page.getByTestId('view-list')).toBeVisible();
  await expect(page.getByTestId('settings-button')).toBeVisible();
  await expect(page.getByTestId('live-indicator')).toBeVisible();

  // Sidebar sections.
  await expect(page.getByTestId('sidebar')).toBeVisible();
  await expect(page.getByTestId('recent-section')).toBeVisible();
  await expect(page.getByTestId('favorites-section')).toBeVisible();
  await expect(page.getByTestId('system-section')).toBeVisible();

  // The fixture root is listed in the default list view.
  await expect(page.getByTestId('file-row-notes.txt')).toBeVisible();
});
