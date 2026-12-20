import type { PDFDocumentProxy } from "pdfjs-dist";
import type { TextItem } from "pdfjs-dist/types/src/display/api";

export type PdfFind = {
  query: string;
  page?: number;
};

export type HitRect = {
  left: number;
  top: number;
  width: number;
  height: number;
};

export type PdfHit = {
  page: number;
  rects: HitRect[];
};

type Transform = (m1: number[], m2: number[]) => number[];

export function buildQueryPattern(query: string): RegExp | null {
  const words = query
    .trim()
    .split(/\s+/)
    .filter(Boolean)
    .map((w) => w.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));

  if (words.length === 0) return null;
  return new RegExp(words.join("\\s*"), "i");
}

type Segment = { item: number; from: number; to: number };

export function matchSegments(
  strings: string[],
  eols: boolean[],
  pattern: RegExp,
): Segment[] {
  const starts: number[] = [];
  let text = "";
  strings.forEach((s, i) => {
    starts.push(text.length);
    text += s;
    if (eols[i]) text += " ";
  });

  const m = pattern.exec(text);
  if (!m) return [];

  const start = m.index;
  const end = start + m[0].length;

  const segments: Segment[] = [];
  strings.forEach((s, i) => {
    const itemStart = starts[i]!;
    const from = Math.max(start, itemStart) - itemStart;
    const to = Math.min(end, itemStart + s.length) - itemStart;
    if (to > from) segments.push({ item: i, from, to });
  });

  return segments;
}

async function findOnPage(
  doc: PDFDocumentProxy,
  pageNumber: number,
  pattern: RegExp,
  transform: Transform,
): Promise<HitRect[] | null> {
  const page = await doc.getPage(pageNumber);
  const content = await page.getTextContent();
  const items = content.items.filter((i): i is TextItem => "str" in i);

  const segments = matchSegments(
    items.map((i) => i.str),
    items.map((i) => i.hasEOL),
    pattern,
  );
  if (segments.length === 0) return null;

  const viewport = page.getViewport({ scale: 1 });

  return segments.map(({ item, from, to }) => {
    const it = items[item]!;
    const tx = transform(viewport.transform, it.transform);
    const fontHeight = Math.hypot(tx[2]!, tx[3]!);
    const len = it.str.length || 1;
    const x = tx[4]! + (it.width * from) / len;
    const width = (it.width * (to - from)) / len;
    const y = tx[5]! - fontHeight;

    return {
      left: x / viewport.width,
      top: y / viewport.height,
      width: width / viewport.width,
      height: (fontHeight * 1.2) / viewport.height,
    };
  });
}

/**
 * Searches the PDF's own text layer for the query, starting at the page the
 * server reported. Scanned PDFs have no text layer, so there only the
 * reported page is known and the hit carries no rectangles.
 */
export async function findInPdf(
  doc: PDFDocumentProxy,
  find: PdfFind,
  transform: Transform,
): Promise<PdfHit | null> {
  const pattern = buildQueryPattern(find.query);
  const hint =
    find.page && find.page >= 1 && find.page <= doc.numPages
      ? find.page
      : undefined;

  if (pattern) {
    const pages = Array.from({ length: doc.numPages }, (_, i) => i + 1);
    const order = hint ? [hint, ...pages.filter((p) => p !== hint)] : pages;

    for (const pageNumber of order) {
      const rects = await findOnPage(doc, pageNumber, pattern, transform);
      if (rects) return { page: pageNumber, rects };
    }
  }

  return hint ? { page: hint, rects: [] } : null;
}
