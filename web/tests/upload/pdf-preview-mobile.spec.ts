import { expect, test } from "@playwright/test";

import {
  attachFiles,
  createThread,
  registerUser,
  replyForm,
  unique,
} from "../helpers";

const IPHONE_UA =
  "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1";

function multiPagePdf(pageCount: number): Buffer {
  const objects: string[] = [
    "<</Type/Catalog/Pages 2 0 R>>",
    "",
    "<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>",
  ];
  const kids: string[] = [];

  for (let i = 0; i < pageCount; i++) {
    const text = `BT /F1 48 Tf 72 700 Td (Page ${i + 1}) Tj ET`;
    const contentId = objects.length + 1;
    objects.push(`<</Length ${text.length}>>\nstream\n${text}\nendstream`);
    const pageId = objects.length + 1;
    objects.push(
      `<</Type/Page/Parent 2 0 R/MediaBox[0 0 612 792]/Resources<</Font<</F1 3 0 R>>>>/Contents ${contentId} 0 R>>`,
    );
    kids.push(`${pageId} 0 R`);
  }

  objects[1] = `<</Type/Pages/Kids[${kids.join(" ")}]/Count ${pageCount}>>`;

  let body = "%PDF-1.4\n";
  const offsets = objects.map((obj, i) => {
    const offset = body.length;
    body += `${i + 1} 0 obj\n${obj}\nendobj\n`;
    return offset;
  });

  const xref = body.length;
  body += `xref\n0 ${objects.length + 1}\n0000000000 65535 f \n`;
  body += offsets.map((o) => `${String(o).padStart(10, "0")} 00000 n \n`).join("");
  body += `trailer\n<</Size ${objects.length + 1}/Root 1 0 R>>\nstartxref\n${xref}\n%%EOF\n`;

  return Buffer.from(body, "latin1");
}

test.describe("PDF preview on iOS", () => {
  test.use({ userAgent: IPHONE_UA });

  test("draws every page instead of an iframe clipped to the first", async ({
    page,
  }) => {
    await registerUser(page, unique("pdf-previewer"));
    await createThread(
      page,
      unique("Thread with a multi-page PDF"),
      "This thread receives a multi-page PDF.",
    );

    await attachFiles(page, [
      {
        name: "skript.pdf",
        mimeType: "application/pdf",
        buffer: multiPagePdf(3),
      },
    ]);

    const form = replyForm(page);
    await expect(
      form.locator(".ProseMirror[contenteditable='true']").getByText("skript.pdf"),
    ).toBeVisible({ timeout: 15000 });
    await form.getByRole("button", { name: "Post" }).click();

    await page.getByTitle("skript.pdf – Vorschau öffnen").last().click();

    const viewer = page.getByRole("document", { name: "skript.pdf" });
    await expect(viewer).toBeVisible({ timeout: 15000 });
    await expect(page.locator("iframe[title='skript.pdf']")).toHaveCount(0);

    const canvases = viewer.locator("canvas");
    await expect(canvases).toHaveCount(3);

    for (let i = 0; i < 3; i++) {
      const canvas = canvases.nth(i);
      await canvas.scrollIntoViewIfNeeded();
      await expect
        .poll(() => canvas.evaluate((c: HTMLCanvasElement) => c.width), {
          timeout: 10000,
        })
        .toBeGreaterThan(0);
    }
  });
});
