import type { PDFDocumentProxy } from "pdfjs-dist";
import { describe, expect, it } from "vitest";

import { buildQueryPattern, findInPdf, matchSegments } from "./findInPdf";

const identity = (_: number[], m: number[]) => m;

function fakeDoc(pages: string[][]): PDFDocumentProxy {
  return {
    numPages: pages.length,
    getPage: async (n: number) => ({
      getViewport: () => ({ width: 100, height: 200, transform: [] }),
      getTextContent: async () => ({
        items: pages[n - 1]!.map((str, i) => ({
          str,
          hasEOL: false,
          width: str.length * 2,
          transform: [1, 0, 0, 10, 10, 50 + i * 20],
        })),
      }),
    }),
  } as unknown as PDFDocumentProxy;
}

describe("matchSegments", () => {
  it("finds a term inside a single item", () => {
    const segments = matchSegments(
      ["Dermatologe testet"],
      [false],
      buildQueryPattern("test")!,
    );
    expect(segments).toEqual([{ item: 0, from: 12, to: 16 }]);
  });

  it("spans items and tolerates missing whitespace between words", () => {
    const segments = matchSegments(
      ["Speichel", "test S"],
      [true, false],
      buildQueryPattern("speichel test")!,
    );
    expect(segments).toEqual([
      { item: 0, from: 0, to: 8 },
      { item: 1, from: 0, to: 4 },
    ]);
  });

  it("escapes regex characters in the query", () => {
    expect(buildQueryPattern("B/C (HIV)")!.test("Hepatitis B/C (HIV)")).toBe(
      true,
    );
    expect(buildQueryPattern("   ")).toBeNull();
  });
});

describe("findInPdf", () => {
  it("returns the page and position of the first match", async () => {
    const doc = fakeDoc([["Anamnese"], ["Kariesrisiko", "Speicheltest"]]);

    const hit = await findInPdf(doc, { query: "speicheltest" }, identity);

    expect(hit?.page).toBe(2);
    expect(hit?.rects).toHaveLength(1);
    expect(hit?.rects[0]!.left).toBeCloseTo(0.1);
    expect(hit?.rects[0]!.top).toBeCloseTo(60 / 200);
  });

  it("falls back to the reported page when the PDF has no text layer", async () => {
    const doc = fakeDoc([[], [], []]);

    const hit = await findInPdf(doc, { query: "test", page: 3 }, identity);

    expect(hit).toEqual({ page: 3, rects: [] });
  });

  it("searches the reported page first", async () => {
    const doc = fakeDoc([["test eins"], ["test zwei"]]);

    const hit = await findInPdf(doc, { query: "test", page: 2 }, identity);

    expect(hit?.page).toBe(2);
  });
});
