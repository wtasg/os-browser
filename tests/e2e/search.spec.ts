import { test, expect } from './fixtures';
import { NOTES_FILENAME, NOTES_TOKEN, README_TOKEN } from './helpers/constants';

// search.spec.ts (plan.md §25): the top-bar search input is visible; filename
// search shows results; selecting a result updates the details panel;
// double-click opens the file; toggling to text mode greps file contents.

test('search input is visible in the top bar', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByTestId('global-search')).toBeVisible();
  await expect(page.getByLabel('Search query')).toBeVisible();
});

test('filename search shows results and updates details on select', async ({ page }) => {
  await page.goto('/');
  await page.getByLabel('Search query').fill(NOTES_FILENAME);
  await page.getByLabel('Search query').press('Enter');

  await expect(page.getByTestId(`search-result-${NOTES_FILENAME}`)).toBeVisible();

  // Single click → details panel updates with the selected file.
  await page.getByTestId(`search-result-${NOTES_FILENAME}`).click();
  await expect(page.getByTestId('details-panel')).toBeVisible();
  await expect(page.getByTestId('details-panel')).toContainText(NOTES_FILENAME);
});

test('double-click a search result opens the file in preview', async ({ page }) => {
  await page.goto('/');
  await page.getByLabel('Search query').fill(NOTES_FILENAME);
  await page.getByLabel('Search query').press('Enter');

  await expect(page.getByTestId(`search-result-${NOTES_FILENAME}`)).toBeVisible();
  await page.getByTestId(`search-result-${NOTES_FILENAME}`).dblclick();

  await expect(page.getByTestId('file-viewer')).toBeVisible();
  await expect(page.locator('.preview-filename')).toHaveText(NOTES_FILENAME);
  await expect(page.getByTestId('file-viewer')).toContainText(NOTES_TOKEN);
});

test('text search mode greps file contents', async ({ page }) => {
  await page.goto('/');
  await page.getByLabel('Search query').fill(README_TOKEN);
  await page.getByLabel('Search query').press('Enter');

  // Filename mode first: a matching file name may not exist, so switch to text.
  await page.getByTestId('search-mode-toggle').click();
  await page.getByTestId('search-mode-text').click();

  // Switching mode re-runs the search; text results show path:line snippets.
  await expect(page.getByTestId('search-text-result-README.md')).toBeVisible();
  await expect(page.getByTestId('search-text-result-README.md')).toContainText(README_TOKEN);
});
