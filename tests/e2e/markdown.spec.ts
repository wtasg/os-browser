import { test, expect } from './fixtures';
import { README_HEADING, README_TOKEN } from './helpers/constants';

// markdown.spec.ts (plan.md §27): double-clicking README.md opens the preview
// in Rendered mode; Raw shows source; switching back to Rendered still renders
// (the step-08 bug-fix regression); Split shows raw left and rendered right;
// repeated mode switching never blanks or errors (diagnostics fixture fails on
// any console/page error).

test('markdown preview renders, raw/split work, and repeated switching stays clean', async ({
  page,
}) => {
  await page.goto('/');

  // Navigate to projects/example and open README.md.
  await page.getByTestId('file-row-projects').dblclick();
  await expect(page.getByTestId('file-row-example')).toBeVisible();
  await page.getByTestId('file-row-example').dblclick();
  await expect(page.getByTestId('file-row-README.md')).toBeVisible();
  await page.getByTestId('file-row-README.md').dblclick();

  await expect(page.getByTestId('file-viewer')).toBeVisible();

  // Default mode is Rendered: heading is formatted as HTML <h2>.
  await expect(page.getByTestId('markdown-rendered-content')).toBeVisible();
  await expect(page.locator('[data-testid="markdown-rendered-content"] h2')).toHaveText(
    README_HEADING,
  );

  // Raw shows the source markdown.
  await page.getByTestId('markdown-mode-raw').click();
  await expect(page.getByTestId('markdown-raw-content')).toBeVisible();
  await expect(page.getByTestId('markdown-raw-content')).toContainText(`## ${README_HEADING}`);

  // Rendered again — still renders (bug-fix regression).
  await page.getByTestId('markdown-mode-rendered').click();
  await expect(page.locator('[data-testid="markdown-rendered-content"] h2')).toHaveText(
    README_HEADING,
  );

  // Split: raw left, rendered right.
  await page.getByTestId('markdown-mode-split').click();
  await expect(page.getByTestId('markdown-split-view')).toBeVisible();
  await expect(page.getByTestId('markdown-split-raw-content')).toContainText(
    `## ${README_HEADING}`,
  );
  await expect(page.locator('[data-testid="markdown-split-rendered-content"] h2')).toHaveText(
    README_HEADING,
  );

  // Repeated Raw → Rendered → Split switching never blanks or errors.
  for (let i = 0; i < 3; i++) {
    await page.getByTestId('markdown-mode-raw').click();
    await expect(page.getByTestId('markdown-raw-content')).toContainText(README_TOKEN);
    await page.getByTestId('markdown-mode-rendered').click();
    await expect(page.locator('[data-testid="markdown-rendered-content"] h2')).toHaveText(
      README_HEADING,
    );
    await page.getByTestId('markdown-mode-split').click();
    await expect(page.locator('[data-testid="markdown-split-rendered-content"] h2')).toHaveText(
      README_HEADING,
    );
  }
});
