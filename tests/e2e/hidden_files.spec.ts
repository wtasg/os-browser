import { test, expect } from './fixtures';
import { BACKEND_URL, HIDDEN_DIR, HIDDEN_FILE } from './helpers/constants';

// hidden_files.spec.ts (plan.md §26): the Hidden toggle is OFF by default, so
// .hidden-file and .hidden-directory are not rendered; toggling ON reveals
// them, and the toggle affects List, Tree, and Directory view modes.

async function resetHiddenOff(): Promise<void> {
  const res = await fetch(`${BACKEND_URL}/api/settings`);
  if (!res.ok) {
    return;
  }
  const settings = (await res.json()) as Record<string, unknown>;
  await fetch(`${BACKEND_URL}/api/settings`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...settings, show_hidden: false }),
  });
}

test.beforeAll(async () => {
  // Guarantee the "default OFF" premise even after an interrupted settings run.
  await resetHiddenOff();
});

test.beforeEach(async () => {
  await resetHiddenOff();
});

test('hidden entries are hidden by default and revealed by the toggle (list view)', async ({
  page,
}) => {
  await page.goto('/');

  const toggle = page.getByTestId('hidden-toggle');
  await expect(toggle).toHaveAttribute('aria-pressed', 'false');

  // Default OFF: hidden entries not rendered.
  await expect(page.getByTestId(`file-row-${HIDDEN_FILE}`)).toHaveCount(0);
  await expect(page.getByText(HIDDEN_DIR, { exact: true })).toHaveCount(0);

  // Toggle ON: both appear.
  await toggle.click();
  await expect(toggle).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByTestId(`file-row-${HIDDEN_FILE}`)).toBeVisible();
  await expect(page.getByText(HIDDEN_DIR, { exact: true })).toBeVisible();
});

test('toggle affects tree view', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('view-tree').click();

  // OFF: no hidden entries in the tree.
  await expect(page.getByText(HIDDEN_FILE, { exact: true })).toHaveCount(0);
  await expect(page.getByText(HIDDEN_DIR, { exact: true })).toHaveCount(0);

  // ON: revealed.
  await page.getByTestId('hidden-toggle').click();
  await expect(page.getByText(HIDDEN_FILE, { exact: true })).toBeVisible();
  await expect(page.getByText(HIDDEN_DIR, { exact: true })).toBeVisible();
});

test('toggle affects directory view', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('view-directory').click();

  await expect(page.getByText(HIDDEN_FILE, { exact: true })).toHaveCount(0);

  await page.getByTestId('hidden-toggle').click();
  await expect(page.getByText(HIDDEN_FILE, { exact: true })).toBeVisible();
  await expect(page.getByText(HIDDEN_DIR, { exact: true })).toBeVisible();
});
