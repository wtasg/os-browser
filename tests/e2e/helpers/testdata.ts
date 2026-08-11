import { mkdir, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { testDataDir, NOTES_FILENAME, NOTES_TOKEN, README_TOKEN, README_HEADING, HIDDEN_DIR, HIDDEN_FILE } from './constants';

// Test data tree (plan.md §23): created fresh on every run under the
// git-ignored tests/e2e/test_data/ directory. The backend is started with
// FILESYSTEM_ROOT pointing here, so the suite never touches the real home
// directory. All file names follow the plan tree; tokens carry the test_e2e_
// prefix per §23.

const README_MD = `# Example Project

## ${README_HEADING}

${README_TOKEN}
`;

const NOTES_TXT = `${NOTES_TOKEN}

A text fixture used by the E2E suite.
`;

// 1x1 transparent PNG (minimal valid, no external dependencies).
const PNG_BYTES = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
);

// Minimal valid single-page PDF (computes a correct xref table so Chromium's
// viewer can parse it).
function minimalPdf(): Buffer {
  const objects = [
    '<< /Type /Catalog /Pages 2 0 R >>',
    '<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
    '<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>',
    '<< /Length 44 >>\nstream\nBT /F1 14 Tf 20 160 Td (test_e2e_pdf) Tj ET\nendstream',
    '<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',
  ];
  let out = '%PDF-1.4\n';
  const offsets: number[] = [];
  for (let i = 1; i <= objects.length; i++) {
    offsets.push(Buffer.byteLength(out));
    out += `${i} 0 obj\n${objects[i - 1]}\nendobj\n`;
  }
  const xrefStart = Buffer.byteLength(out);
  out += `xref\n0 ${objects.length + 1}\n0000000000 65535 f \n`;
  for (const off of offsets) {
    out += `${String(off).padStart(10, '0')} 00000 n \n`;
  }
  out += `trailer\n<< /Size ${objects.length + 1} /Root 1 0 R >>\nstartxref\n${xrefStart}\n%%EOF\n`;
  return Buffer.from(out, 'latin1');
}

// buildTestData creates the full fixture tree, replacing any previous content.
export async function buildTestData(): Promise<void> {
  await mkdir(testDataDir, { recursive: true });

  const dirs = [
    'Documents',
    'Downloads',
    'Pictures',
    'Videos',
    'projects/example/src',
    HIDDEN_DIR,
  ];
  for (const dir of dirs) {
    await mkdir(join(testDataDir, dir), { recursive: true });
  }

  const files: Record<string, string | Buffer> = {
    [join('projects', 'example', 'README.md')]: README_MD,
    [join('projects', 'example', 'src', 'index.ts')]: `export const answer = 42;\n`,
    [NOTES_FILENAME]: NOTES_TXT,
    'image.png': PNG_BYTES,
    'document.pdf': minimalPdf(),
    [HIDDEN_FILE]: 'hidden\n',
    [join(HIDDEN_DIR, 'inner.txt')]: 'inside hidden directory\n',
    [join('Documents', 'meeting-notes.txt')]: 'meeting notes fixture\n',
    [join('Downloads', 'archive.zip')]: 'not a real zip, never opened\n',
    [join('Pictures', 'wallpaper.png')]: PNG_BYTES,
    [join('Videos', 'clip.mp4')]: 'not a real video, never opened\n',
  };

  await Promise.all(
    Object.entries(files).map(([rel, content]) =>
      writeFile(join(testDataDir, rel), content),
    ),
  );
}
