import { test, expect } from './fixtures';
import { BACKEND_URL, NOTES_FILENAME } from './helpers/constants';

// favorites.spec.ts (plan.md §24.2): star toggles gold, appears in the sidebar,
// persists across reload (Postgres), sidebar favorite navigates, removal
// hollows the star, and Open Favorites shows the favorites view.

async function deleteFavoriteByName(name: string): Promise<void> {
  const res = await fetch(`${BACKEND_URL}/api/favorites`);
  if (!res.ok) {
    return;
  }
  const favorites = (await res.json()) as { id: number; name: string }[];
  for (const fav of favorites.filter((f) => f.name === name)) {
    await fetch(`${BACKEND_URL}/api/favorites`, {
      method: 'DELETE',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: fav.id }),
    });
  }
}

test.beforeEach(async () => {
  // Deterministic state: no leftover favorites for the fixtures we star.
  await deleteFavoriteByName(NOTES_FILENAME);
  await deleteFavoriteByName('projects');
});

test.afterAll(async () => {
  await deleteFavoriteByName(NOTES_FILENAME);
  await deleteFavoriteByName('projects');
});

test('star toggles gold, persists across reload, and removal hollows it', async ({ page }) => {
  await page.goto('/');

  const star = page.getByTestId(`star-${NOTES_FILENAME}`);
  await expect(star).toHaveAttribute('aria-pressed', 'false');
  await expect(star).toHaveText('☆');

  // Star → turns gold / active.
  await star.click();
  await expect(star).toHaveAttribute('aria-pressed', 'true');
  await expect(star).toHaveText('★');
  await expect(star).toHaveClass(/active/);

  // Appears in the sidebar favorites list.
  await expect(page.getByTestId(`favorite-${NOTES_FILENAME}`)).toBeVisible();

  // Reload → still active (persisted in Postgres).
  await page.reload();
  await expect(page.getByTestId(`star-${NOTES_FILENAME}`)).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByTestId(`favorite-${NOTES_FILENAME}`)).toBeVisible();

  // Remove → star hollow, sidebar entry gone.
  await page.getByTestId(`star-${NOTES_FILENAME}`).click();
  await expect(page.getByTestId(`star-${NOTES_FILENAME}`)).toHaveAttribute('aria-pressed', 'false');
  await expect(page.getByTestId(`star-${NOTES_FILENAME}`)).toHaveText('☆');
  await expect(page.getByTestId(`favorite-${NOTES_FILENAME}`)).toHaveCount(0);
});

test('sidebar favorite navigates to a file and to a directory', async ({ page }) => {
  await page.goto('/');

  // Star a file and a directory.
  await page.getByTestId(`star-${NOTES_FILENAME}`).click();
  await page.getByTestId('star-projects').click();
  await expect(page.getByTestId(`favorite-${NOTES_FILENAME}`)).toBeVisible();
  await expect(page.getByTestId('favorite-projects')).toBeVisible();

  // File favorite → opens the preview.
  await page.getByTestId(`favorite-${NOTES_FILENAME}`).click();
  await expect(page.getByTestId('file-viewer')).toBeVisible();
  await expect(page.locator('.preview-filename')).toHaveText(NOTES_FILENAME);
  await page.getByTestId('file-viewer-close').click();

  // Directory favorite → navigates into it.
  await page.getByTestId('favorite-projects').click();
  await expect(page.getByTestId('file-row-example')).toBeVisible();

  // Clean up: return home, then unstar the directory (its star lives on the
  // root listing) and the file.
  await page.getByTestId('breadcrumbs').getByRole('button', { name: 'Home' }).click();
  await expect(page.getByTestId('star-projects')).toBeVisible();
  await page.getByTestId('star-projects').click();
  await expect(page.getByTestId('favorite-projects')).toHaveCount(0);
  await page.getByTestId(`star-${NOTES_FILENAME}`).click();
  await expect(page.getByTestId(`favorite-${NOTES_FILENAME}`)).toHaveCount(0);
});

test('Open Favorites button shows the favorites view', async ({ page }) => {
  await page.goto('/');

  await page.getByTestId(`star-${NOTES_FILENAME}`).click();
  await expect(page.getByTestId(`favorite-${NOTES_FILENAME}`)).toBeVisible();

  await page.getByTestId('favorites-open').click();
  // Favorites view lists the favorited file.
  await expect(page.getByText(NOTES_FILENAME, { exact: true })).toBeVisible();
  await expect(page.getByTestId('favorites-section')).toBeVisible();
});
