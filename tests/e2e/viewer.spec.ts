import { test, expect } from './fixtures';

// viewer.spec.ts (plan.md §28): opening .txt, .md, .pdf, and .png files shows
// the preview with the Close button (×) to the LEFT of the filename in the
// header; closing returns to the previous view.

async function expectCloseLeftOfFilename(page: import('@playwright/test').Page): Promise<void> {
  const close = page.getByTestId('file-viewer-close');
  const filename = page.locator('.preview-filename');
  await expect(close).toBeVisible();
  await expect(filename).toBeVisible();
  const closeBox = await close.boundingBox();
  const nameBox = await filename.boundingBox();
  expect(closeBox, 'close bounding box').not.toBeNull();
  expect(nameBox, 'filename bounding box').not.toBeNull();
  expect(closeBox!.x, 'Close button should be left of the filename').toBeLessThan(nameBox!.x);
}

test('text file: opens, close is left of filename, close returns to view', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('file-row-notes.txt').dblclick();
  await expect(page.getByTestId('file-viewer')).toBeVisible();
  await expect(page.locator('.preview-filename')).toHaveText('notes.txt');

  await expectCloseLeftOfFilename(page);

  await page.getByTestId('file-viewer-close').click();
  await expect(page.getByTestId('file-viewer')).toHaveCount(0);
  await expect(page.getByTestId('file-row-notes.txt')).toBeVisible();
});

test('markdown file: opens, close is left of filename, close returns to view', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('file-row-projects').dblclick();
  await expect(page.getByTestId('file-row-example')).toBeVisible();
  await page.getByTestId('file-row-example').dblclick();
  await expect(page.getByTestId('file-row-README.md')).toBeVisible();
  await page.getByTestId('file-row-README.md').dblclick();

  await expect(page.getByTestId('file-viewer')).toBeVisible();
  await expect(page.locator('.preview-filename')).toHaveText('README.md');
  await expectCloseLeftOfFilename(page);

  await page.getByTestId('file-viewer-close').click();
  await expect(page.getByTestId('file-viewer')).toHaveCount(0);
  await expect(page.getByTestId('file-row-README.md')).toBeVisible();
});

test('pdf file: opens with the close button left of the filename', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('file-row-document.pdf').dblclick();
  await expect(page.getByTestId('file-viewer')).toBeVisible();
  await expect(page.locator('.preview-filename')).toHaveText('document.pdf');
  await expectCloseLeftOfFilename(page);
});

test('image file: opens with the close button left of the filename', async ({ page }) => {
  await page.goto('/');
  await page.getByTestId('file-row-image.png').dblclick();
  await expect(page.getByTestId('file-viewer')).toBeVisible();
  await expect(page.locator('.preview-filename')).toHaveText('image.png');
  await expectCloseLeftOfFilename(page);
});
