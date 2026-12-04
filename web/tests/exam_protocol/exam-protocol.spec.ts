import { Download, Page, expect, test } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { inflateRawSync } from "node:zlib";

import {
  createAdmin,
  login,
  withAdminAccessKey,
} from "../access_key_admin_assignment";
import {
  PASSWORD,
  clearOverlays,
  dismissOnboarding,
  registerUser,
  unique,
} from "../helpers";

const MULTI_FIELDS = [
  "question_sharing",
  "examiner_style",
  "question_difficulty",
  "grading",
  "atmosphere",
];

async function downloadBytes(page: Page, click: () => Promise<void>) {
  const [download] = await Promise.all([
    page.waitForEvent("download"),
    click(),
  ]);
  return {
    download,
    bytes: await readFile(await (download as Download).path()),
  };
}

function readZipEntry(zip: Buffer, name: string) {
  let offset = 0;
  while ((offset = zip.indexOf("PK\x03\x04", offset, "binary")) !== -1) {
    const method = zip.readUInt16LE(offset + 8);
    const size = zip.readUInt32LE(offset + 18);
    const nameLength = zip.readUInt16LE(offset + 26);
    const extraLength = zip.readUInt16LE(offset + 28);
    const entry = zip.toString("utf8", offset + 30, offset + 30 + nameLength);
    const start = offset + 30 + nameLength + extraLength;
    if (entry === name) {
      const data = zip.subarray(start, start + size);
      return (method === 8 ? inflateRawSync(data) : data).toString("utf8");
    }
    offset = start;
  }
  throw new Error(`${name} not found in zip`);
}

async function pdfText(bytes: Buffer) {
  const pdfjs = await import("pdfjs-dist/legacy/build/pdf.mjs");
  const doc = await pdfjs.getDocument({ data: new Uint8Array(bytes) }).promise;
  const pages: string[] = [];
  for (let i = 1; i <= doc.numPages; i++) {
    const content = await (await doc.getPage(i)).getTextContent();
    const text = content.items
      .map((item) =>
        "str" in item ? item.str + (item.hasEOL ? "\n" : "") : "",
      )
      .join("");
    pages.push(text.replace(/[ \t]+/g, " "));
  }
  return pages;
}

async function createLockedCategory(seed: string, memberHandle: string) {
  return withAdminAccessKey(
    async ({
      categoryCreate,
      accessPassCreate,
      accessGrantSet,
      adminSettingsUpdate,
    }) => {
      await adminSettingsUpdate({ services: { exam: { enabled: true } } });
      const category = await categoryCreate({
        colour: "#3b82f6",
        description: `Z1 ${seed}`,
        name: `Z1 ${seed}`,
        slug: `z1-${seed}`,
      });
      const pass = await accessPassCreate({
        name: `Z1-Pass ${seed}`,
        price_label: "10 €",
        category_ids: [category.id],
      });
      await accessGrantSet(pass.id, memberHandle, {});
      return category;
    },
  );
}

async function fillRemainingFields(page: Page) {
  for (const id of MULTI_FIELDS) {
    await page.locator(`[data-field="${id}"] label`).nth(1).click();
  }
  await page
    .locator('[data-field="examiner_quirks"] textarea')
    .fill("Unterbricht nie");
  await page
    .locator('[data-field="general_advice"] textarea')
    .fill("Fachsprache");
  await page.locator('[data-field="study_tips"] textarea').fill("Skript Z1");
  await page.locator('[data-field="grade"] select').selectOption("2");
  await page
    .locator('[data-field="questions"] textarea')
    .fill("1) Schultergelenk\n2) Plexus brachialis");
}

function saveIndicator(page: Page) {
  return page.getByTestId("exam-save-indicator").first();
}

async function enterFirstName(page: Page, name: string) {
  const form = page.getByTestId("exam-first-name");
  await expect(form).toContainText("deleted automatically");
  await form.locator('input[name="first_name"]').fill(name);
  await form.getByRole("button", { name: "Continue" }).click();
  await expect(form).toBeHidden({ timeout: 15000 });
}

test("exam protocol survey from start to export", async ({ page, browser }) => {
  test.setTimeout(180_000);
  const seed = unique("gp");
  const title = `Physikum ${seed}`;
  const examiner = `Dr. Koch ${seed}`;
  const memberHandle = unique("pruefling");

  const memberContext = await browser.newContext();
  const member = await memberContext.newPage();
  await registerUser(member, memberHandle);

  const category = await createLockedCategory(seed, memberHandle);

  const adminHandle = unique("fachschaft");
  await createAdmin(page.context(), adminHandle, PASSWORD);
  await login(page, adminHandle, PASSWORD);
  await dismissOnboarding(page);

  await page.goto("/gedankenprotokolle");
  await clearOverlays(page);
  await page.getByRole("button", { name: "Start survey" }).click();
  const dialog = page.getByRole("dialog");
  const examSelect = dialog.getByRole("combobox", { name: "Exam" });
  await examSelect.selectOption({ label: "Staatsexamen" });
  await expect(dialog.getByText("MKG", { exact: true })).toBeVisible();
  await expect(dialog.getByRole("textbox", { name: "Title" })).toHaveValue(
    /^Fragensammlung zum Staatsexamen (Frühjahr|Herbst) \d{4}$/,
  );
  await examSelect.selectOption({ label: "Physikum" });
  await expect(dialog.getByText("Anatomie", { exact: true })).toBeVisible();
  await dialog
    .getByRole("combobox", { name: "Category" })
    .selectOption({ label: category.name });
  await dialog.getByRole("textbox", { name: "Title" }).fill(title);
  await dialog.getByRole("button", { name: "Start survey" }).click();
  await expect(page).toHaveURL(/\/gedankenprotokolle\/[a-z0-9]{20}/, {
    timeout: 15000,
  });
  const surveyURL = new URL(page.url()).pathname;
  await expect(page.getByRole("heading", { name: title })).toBeVisible();

  await member.goto(`/d/${category.slug}`);
  const threadCard = member
    .getByTestId("exam-survey-thread-card")
    .filter({ hasText: title });
  await expect(threadCard).toBeVisible({ timeout: 15000 });
  await expect(threadCard).toContainText("0 of 4 subjects done");
  await threadCard.getByRole("link", { name: "Take part now" }).click();
  await member.waitForURL(`**${surveyURL}?tab=mine`);

  await member.goto("/gedankenprotokolle");
  await member
    .getByTestId("exam-survey-item")
    .filter({ hasText: title })
    .click();
  await member.waitForURL(`**${surveyURL}**`);
  await enterFirstName(member, "Anna");
  const anatomy = member.locator('[data-subject="anatomie"]');
  await anatomy.getByRole("link", { name: "Write" }).click();
  await member.waitForURL(`**${surveyURL}/anatomie`);

  await member.locator('[data-field="examiner"] input').fill(examiner);
  await expect(saveIndicator(member)).toHaveAttribute("data-state", "saved", {
    timeout: 15000,
  });

  await member.reload();
  await expect(member.locator('[data-field="examiner"] input')).toHaveValue(
    examiner,
  );

  await member.getByRole("button", { name: "Submit" }).click();
  await expect(member.getByText(/Still missing:/).first()).toBeVisible();

  await fillRemainingFields(member);

  await member.getByRole("button", { name: "Submit" }).click();
  await expect(member.locator('[data-status="submitted"]')).toBeVisible({
    timeout: 15000,
  });

  await member.goto(`/d/${category.slug}`);
  await expect(threadCard).toContainText("1 of 4 subjects done", {
    timeout: 15000,
  });
  await expect(
    threadCard.locator('[data-subject-status="submitted"]'),
  ).toHaveCount(1);
  await expect(
    threadCard.getByRole("link", { name: "Continue writing" }),
  ).toBeVisible();

  await page.goto(`${surveyURL}?tab=participants`);
  const row = page.locator(
    `[data-testid="exam-participant"][data-handle="${memberHandle}"]`,
  );
  await expect(row).toBeVisible({ timeout: 15000 });
  await expect(row).toContainText("1/4");
  await expect(row.getByTestId("exam-participant-first-name")).toHaveText(
    "(Anna)",
  );

  await row.getByRole("button", { expanded: false }).click();
  await expect(row.getByText(examiner)).toBeVisible();
  await expect(
    row.getByText("Plexus brachialis", { exact: false }),
  ).toBeVisible();

  await row.getByText("Deposit refunded").first().click();
  await page.reload();
  await expect(
    row.getByRole("checkbox", { name: "Deposit refunded" }),
  ).toBeChecked();

  await page.getByRole("tab", { name: "Export" }).click();
  await expect(page.getByTestId("exam-export-count")).toContainText("1");

  const pdf = await downloadBytes(page, () =>
    page.getByRole("button", { name: "Download PDF" }).click(),
  );
  expect(pdf.download.suggestedFilename()).toBe(`${title}.pdf`);
  expect(pdf.bytes.subarray(0, 4).toString()).toBe("%PDF");
  const [firstPage] = await pdfText(pdf.bytes);
  expect(firstPage).toContain(`${title}:`);
  expect(firstPage).toContain("Anatomie");
  expect(firstPage).toContain("Prüfer:");
  expect(firstPage).toContain(examiner);
  expect(firstPage).not.toContain(memberHandle);

  const docx = await downloadBytes(page, () =>
    page.getByRole("button", { name: "Download Word" }).click(),
  );
  expect(docx.download.suggestedFilename()).toBe(`${title}.docx`);
  expect(docx.bytes.subarray(0, 2).toString()).toBe("PK");
  const xml = readZipEntry(docx.bytes, "word/document.xml");
  expect(xml).toContain("Prüfer:");
  expect(xml).toContain(examiner);
  expect(xml).toContain("Plexus brachialis");
  expect(xml).not.toContain(memberHandle);

  await memberContext.close();
});

test("exam protocol editor keeps unsaved text, resolves conflicts and moves on", async ({
  page,
}) => {
  test.setTimeout(120_000);
  const seed = unique("gpe");
  const memberHandle = unique("pruefling");
  const context = page.context();

  await registerUser(page, memberHandle);
  await dismissOnboarding(page);
  const category = await createLockedCategory(seed, memberHandle);
  const survey = await withAdminAccessKey(({ examSurveyCreate }) =>
    examSurveyCreate({
      title: `Physikum ${seed}`,
      category_id: category.id,
      subjects: [
        { id: "anatomie", name: "Anatomie" },
        { id: "physiologie", name: "Physiologie" },
      ],
    }),
  );
  const editorURL = (subject: string) =>
    `/gedankenprotokolle/${survey.id}/${subject}`;

  await page.goto(editorURL("anatomie"));
  await enterFirstName(page, "Ben");
  const examiner = page.locator('[data-field="examiner"] input');
  await expect(examiner).toBeEditable();

  await context.setOffline(true);
  await examiner.fill("Dr. Offline");
  await expect(saveIndicator(page)).toHaveAttribute("data-state", "error", {
    timeout: 15000,
  });
  await page.close();
  await context.setOffline(false);

  const editor = await context.newPage();
  await editor.goto(editorURL("anatomie"));
  await expect(
    editor.getByText("Unsaved changes from this device were restored."),
  ).toBeVisible();
  await expect(editor.locator('[data-field="examiner"] input')).toHaveValue(
    "Dr. Offline",
  );
  await expect(saveIndicator(editor)).toHaveAttribute("data-state", "saved", {
    timeout: 15000,
  });

  await fillRemainingFields(editor);
  await editor.getByRole("button", { name: "Submit" }).click();
  await expect(editor.locator('[data-status="submitted"]')).toBeVisible({
    timeout: 15000,
  });
  await expect(
    editor
      .getByTestId("exam-subject-nav")
      .getByRole("link", { name: /Anatomie/ })
      .locator("[data-subject-status]"),
  ).toHaveAttribute("data-subject-status", "submitted");

  const questions = editor.locator('[data-field="questions"] textarea');
  await questions.fill(
    Array.from({ length: 40 }, (_, i) => `${i + 1}) Frage`).join("\n"),
  );
  expect(
    await questions.evaluate((el) => el.scrollHeight - el.clientHeight),
  ).toBeLessThanOrEqual(1);
  await expect(saveIndicator(editor)).toHaveAttribute("data-state", "saved", {
    timeout: 15000,
  });

  const hint = editor.getByTestId("exam-submit-hint");
  await questions.fill("");
  await expect(hint).toHaveAttribute("data-kind", "withdraw-warning");
  await expect(editor.locator('[data-status="draft"]')).toBeVisible({
    timeout: 15000,
  });
  await expect(hint).toHaveAttribute("data-kind", "withdrawn");
  await expect(hint).toContainText("Submission withdrawn");

  await questions.fill("1) Schultergelenk");
  await editor.getByRole("button", { name: "Submit again" }).click();
  await expect(editor.locator('[data-status="submitted"]')).toBeVisible({
    timeout: 15000,
  });
  await expect(hint).toHaveAttribute("data-kind", "submitted");

  await editor.getByRole("link", { name: "Next: Physiologie" }).click();
  await editor.waitForURL(`**${editorURL("physiologie")}`);

  const other = await context.newPage();
  await other.goto(editorURL("physiologie"));
  await expect(other.locator('[data-field="examiner"] input')).toBeEditable();

  await editor.locator('[data-field="examiner"] input').fill("Dr. Erster");
  await expect(saveIndicator(editor)).toHaveAttribute("data-state", "saved", {
    timeout: 15000,
  });

  await other.locator('[data-field="examiner"] input').fill("Dr. Zweiter");
  await expect(saveIndicator(other)).toHaveAttribute("data-state", "conflict", {
    timeout: 15000,
  });
  await other.getByRole("button", { name: "Keep my version" }).click();
  await expect(saveIndicator(other)).toHaveAttribute("data-state", "saved", {
    timeout: 15000,
  });

  await editor.reload();
  await expect(editor.locator('[data-field="examiner"] input')).toHaveValue(
    "Dr. Zweiter",
  );
});

test("exam protocol admin settings save with untouched required fields", async ({
  page,
}) => {
  const adminHandle = unique("fachschaft");
  await createAdmin(page.context(), adminHandle, PASSWORD);
  await login(page, adminHandle, PASSWORD);

  async function save() {
    const [response] = await Promise.all([
      page.waitForResponse(
        (r) =>
          r.url().endsWith("/api/admin") && r.request().method() === "PATCH",
      ),
      page.getByRole("button", { name: "Save", exact: true }).click(),
    ]);
    expect(response.status()).toBe(200);
    return JSON.parse(response.request().postData() ?? "{}");
  }

  await page.goto("/admin?tab=exam_protocols");
  await clearOverlays(page);
  const body = await save();
  expect(body.services.exam.required_fields).not.toHaveProperty("grade");

  const grade = page.getByRole("checkbox", { name: "Note", exact: true });
  await grade.click({ force: true });
  await expect(grade).not.toBeChecked();
  expect((await save()).services.exam.required_fields.grade).toBe(false);

  await page.reload();
  await expect(grade).not.toBeChecked();
  await grade.click({ force: true });
  expect((await save()).services.exam.required_fields.grade).toBe(true);
});
