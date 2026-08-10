// Minimal, dependency-free markdown renderer for the preview (plan.md §14).
//
// Safety model: the entire source is HTML-escaped BEFORE any parsing, so raw
// HTML in a document is inert text. Only tags emitted by this module can
// appear in the output, and link URLs are restricted to http(s)/mailto and
// relative targets (never javascript: or other schemes). The rendered output
// is safe to assign to innerHTML.

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

// safeUrl allows http(s)/mailto links and relative targets; any other scheme
// (javascript:, data:, ...) is rejected so it renders as plain text.
function safeUrl(url: string): string | null {
  const trimmed = url.trim();
  if (/^(https?|mailto):/i.test(trimmed)) {
    return trimmed;
  }
  if (/^[a-z][a-z0-9+.-]*:/i.test(trimmed)) {
    return null;
  }
  return trimmed;
}

// inline renders inline markdown: code spans, links, strong, emphasis,
// strikethrough. It recurses into the content of wraps, which is safe
// because every call operates on a strictly shorter string.
function inline(text: string): string {
  const out: string[] = [];
  let i = 0;
  while (i < text.length) {
    const ch = text[i];
    if (ch === '`') {
      const code = /^`+([^`]*)`/.exec(text.slice(i));
      if (code) {
        out.push(`<code>${code[1]}</code>`);
        i += code[0].length;
        continue;
      }
    }
    if (ch === '[') {
      const link = /^\[([^\]]*)\]\(([^)]*)\)/.exec(text.slice(i));
      if (link) {
        const url = safeUrl(link[2]);
        if (url !== null) {
          out.push(
            `<a href="${escapeHtml(url)}" target="_blank" rel="noopener noreferrer">${inline(link[1])}</a>`,
          );
          i += link[0].length;
          continue;
        }
      }
    }
    if (ch === '*') {
      const strong = /^\*\*([^*]+)\*\*/.exec(text.slice(i));
      if (strong) {
        out.push(`<strong>${inline(strong[1])}</strong>`);
        i += strong[0].length;
        continue;
      }
      const em = /^\*([^*\n]+)\*/.exec(text.slice(i));
      if (em) {
        out.push(`<em>${inline(em[1])}</em>`);
        i += em[0].length;
        continue;
      }
    }
    if (ch === '_') {
      const strong = /^__([^_]+)__/.exec(text.slice(i));
      if (strong) {
        out.push(`<strong>${inline(strong[1])}</strong>`);
        i += strong[0].length;
        continue;
      }
      const em = /^_([^_\n]+)_/.exec(text.slice(i));
      if (em) {
        out.push(`<em>${inline(em[1])}</em>`);
        i += em[0].length;
        continue;
      }
    }
    if (ch === '~' && text[i + 1] === '~') {
      const strike = /^~~([^~]+)~~/.exec(text.slice(i));
      if (strike) {
        out.push(`<del>${inline(strike[1])}</del>`);
        i += strike[0].length;
        continue;
      }
    }
    out.push(ch);
    i += 1;
  }
  return out.join('');
}

const LIST_ITEM = /^\s*[-*+]\s+(.*)$/;
const ORDERED_ITEM = /^\s*\d+\.\s+(.*)$/;
const QUOTE_LINE = /^>\s?/;

// renderMarkdown parses block structure on the RAW source (so markers like
// '>' stay intact) and escapes only leaf text content before inline parsing.
// The output is always a safe subset of HTML: everything the user wrote is
// escaped, and only this module's own tags can appear.
export function renderMarkdown(source: string): string {
  const lines = source.replace(/\r\n?/g, '\n').split('\n');
  const out: string[] = [];
  let i = 0;
  const para: string[] = [];

  function flushPara(): void {
    if (para.length > 0) {
      out.push(`<p>${inline(escapeHtml(para.join(' ')))}</p>`);
      para.length = 0;
    }
  }

  while (i < lines.length) {
    const line = lines[i];

    if (line.trim() === '') {
      flushPara();
      i++;
      continue;
    }

    if (/^\s*```/.test(line)) {
      flushPara();
      const buf: string[] = [];
      i++;
      while (i < lines.length && !/^\s*```\s*$/.test(lines[i])) {
        buf.push(lines[i]);
        i++;
      }
      i++;
      out.push(`<pre><code>${escapeHtml(buf.join('\n'))}</code></pre>`);
      continue;
    }

    const heading = /^(#{1,6})\s+(.*)$/.exec(line);
    if (heading) {
      flushPara();
      const level = heading[1].length;
      out.push(`<h${level}>${inline(escapeHtml(heading[2]))}</h${level}>`);
      i++;
      continue;
    }

    if (/^\s{0,3}([-*_])\1{2,}\s*$/.test(line)) {
      flushPara();
      out.push('<hr>');
      i++;
      continue;
    }

    if (QUOTE_LINE.test(line)) {
      flushPara();
      const buf: string[] = [];
      while (i < lines.length && QUOTE_LINE.test(lines[i])) {
        buf.push(lines[i].replace(QUOTE_LINE, ''));
        i++;
      }
      out.push(`<blockquote><p>${inline(escapeHtml(buf.join(' ')))}</p></blockquote>`);
      continue;
    }

    if (LIST_ITEM.test(line)) {
      flushPara();
      const items: string[] = [];
      let last = -1;
      while (i < lines.length) {
        const m = LIST_ITEM.exec(lines[i]);
        if (m) {
          items.push(`<li>${inline(escapeHtml(m[1]))}</li>`);
          last = items.length - 1;
          i++;
          continue;
        }
        if (lines[i].trim() === '' || startsBlock(lines[i])) {
          break;
        }
        if (last >= 0) {
          const li = items[last];
          items[last] = `${li.slice(0, li.length - 5)} ${inline(escapeHtml(lines[i].trim()))}</li>`;
          i++;
          continue;
        }
        break;
      }
      out.push(`<ul>${items.join('')}</ul>`);
      continue;
    }

    if (ORDERED_ITEM.test(line)) {
      flushPara();
      const items: string[] = [];
      let last = -1;
      while (i < lines.length) {
        const m = ORDERED_ITEM.exec(lines[i]);
        if (m) {
          items.push(`<li>${inline(escapeHtml(m[1]))}</li>`);
          last = items.length - 1;
          i++;
          continue;
        }
        if (lines[i].trim() === '' || startsBlock(lines[i])) {
          break;
        }
        if (last >= 0) {
          const li = items[last];
          items[last] = `${li.slice(0, li.length - 5)} ${inline(escapeHtml(lines[i].trim()))}</li>`;
          i++;
          continue;
        }
        break;
      }
      out.push(`<ol>${items.join('')}</ol>`);
      continue;
    }

    para.push(line);
    i++;
  }
  flushPara();
  return out.join('\n');
}

// startsBlock reports whether a line begins a new block construct (quote,
// heading, fenced code, or horizontal rule) so a list continuation stops
// instead of swallowing the following block.
function startsBlock(line: string): boolean {
  return (
    QUOTE_LINE.test(line) ||
    /^(#{1,6})\s/.test(line) ||
    /^\s*```/.test(line) ||
    /^\s{0,3}([-*_])\1{2,}\s*$/.test(line)
  );
}
