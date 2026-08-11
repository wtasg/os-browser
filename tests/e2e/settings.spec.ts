import { test, expect } from './fixtures';
import { BACKEND_URL } from './helpers/constants';

// settings.spec.ts (plan.md §29): the gear opens Settings; View/Search tabs
// switch; enabling "Show hidden files by default" and saving persists across a
// reload so the top-bar Hidden toggle defaults ON. State is restored to OFF at
// the end so later runs keep the §26 "default OFF" premise.

async function saveHidden(showHidden: boolean): Promise<void> {
  const res = await fetch(`${BACKEND_URL}/api/settings`);
  const settings = (await res.json()) as Record<string, unknown>;
  await fetch(`${BACKEND_URL}/api/settings`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...settings, show_hidden: showHidden }),
  });
}

test.afterAll(async () => {
  await saveHidden(false);
});

test('gear opens settings, tabs switch, show-hidden persists across reload', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('settings-button').click();

  // Settings view with the View tab active.
  await expect(page.getByTestId('settings-tab-view')).toBeVisible();
  await expect(page.getByTestId('settings-tab-view')).toHaveAttribute('aria-selected', 'true');

  // Switch to the Search tab and back.
  await page.getByTestId('settings-tab-search').click();
  await expect(page.getByTestId('settings-tab-search')).toHaveAttribute('aria-selected', 'true');
  await expect(page.getByRole('tabpanel', { name: 'Search' })).toBeVisible();
  await page.getByTestId('settings-tab-view').click();
  await expect(page.getByTestId('settings-tab-view')).toHaveAttribute('aria-selected', 'true');

  // Enable "Show hidden files by default" and save.
  await page.getByTestId('settings-show-hidden').check();
  await page.getByTestId('settings-save').click();
  await expect(page.getByText('Saved')).toBeVisible();

  // Reload → the top-bar Hidden toggle defaults ON.
  await page.reload();
  await expect(page.getByTestId('hidden-toggle')).toHaveAttribute('aria-pressed', 'true');

  // Restore OFF for other specs.
  await page.getByTestId('settings-button').click();
  await page.getByTestId('settings-show-hidden').uncheck();
  await page.getByTestId('settings-save').click();
  await expect(page.getByText('Saved')).toBeVisible();
  await page.reload();
  await expect(page.getByTestId('hidden-toggle')).toHaveAttribute('aria-pressed', 'false');
});
