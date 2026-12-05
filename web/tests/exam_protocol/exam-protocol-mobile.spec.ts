import { Locator, Page, expect, test } from "@playwright/test";

import { withAdminAccessKey } from "../access_key_admin_assignment";
import { dismissOnboarding, registerUser, unique } from "../helpers";

import {
  createLockedCategory,
  fillRemainingFields,
  gradeButton,
} from "./exam_helpers";

test.use({
  viewport: { width: 375, height: 812 },
  hasTouch: true,
  isMobile: true,
});

const SUBJECTS = [
  { id: "anatomie", name: "Anatomie" },
  { id: "biochemie", name: "Biochemie" },
  { id: "physiologie", name: "Physiologie" },
  { id: "psychologie", name: "Psychologie und Soziologie" },
  { id: "terminologie", name: "Medizinische Terminologie" },
];

async function fontSize(locator: Locator) {
  return locator.evaluate((el) => parseFloat(getComputedStyle(el).fontSize));
}

async function isTopmost(page: Page, locator: Locator) {
  const box = await locator.boundingBox();
  if (!box) return false;
  return locator.evaluate(
    (el, { x, y }) => el.contains(document.elementFromPoint(x, y)),
    { x: box.x + box.width / 2, y: box.y + box.height / 2 },
  );
}

test("exam protocol editor is usable on a phone", async ({ page }) => {
  test.setTimeout(120_000);
  const seed = unique("gpm");
  const memberHandle = unique("pruefling");

  await registerUser(page, memberHandle);
  await dismissOnboarding(page);
  const category = await createLockedCategory(seed, memberHandle);
  const survey = await withAdminAccessKey(({ examSurveyCreate }) =>
    examSurveyCreate({
      title: `Physikum ${seed}`,
      category_id: category.id,
      subjects: SUBJECTS,
    }),
  );
  const editorURL = (subject: string) =>
    `/gedankenprotokolle/${survey.id}/${subject}`;

  await page.goto(editorURL("anatomie"));

  const examiner = page.locator('[data-field="examiner"] input');
  await expect(examiner).toBeEditable();

  for (const field of [
    examiner,
    page.locator('[data-field="questions"] textarea'),
    gradeButton(page, 1),
    page.locator("#exam-field-atmosphere"),
  ]) {
    expect(await fontSize(field)).toBeGreaterThanOrEqual(16);
  }

  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBe(true);

  const submit = page.getByRole("button", { name: "Submit" });
  await expect(submit).toBeInViewport();
  expect(await isTopmost(page, submit)).toBe(true);

  const chip = page.locator('[data-field="atmosphere"] label').nth(1);
  expect((await chip.boundingBox())!.height).toBeGreaterThanOrEqual(44);
  const grade = await gradeButton(page, 3).boundingBox();
  expect(grade!.height).toBeGreaterThanOrEqual(40);

  const bar = page.getByTestId("exam-submit-bar");
  const questions = page.locator('[data-field="questions"] textarea');
  await questions.focus();
  await expect(bar).toBeHidden();
  await questions.blur();
  await expect(bar).toBeVisible();

  await fillRemainingFields(page);
  await examiner.fill("Dr. Handy");
  await submit.tap();
  await expect(page.locator('[data-status="submitted"]')).toBeVisible({
    timeout: 15000,
  });

  await page.goto(editorURL("terminologie"));
  const nav = page.getByTestId("exam-subject-nav");
  const last = nav.getByRole("link", { name: /Medizinische Terminologie/ });
  await expect(last).toBeInViewport();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBe(true);
});
