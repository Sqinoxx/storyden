import { Locator, Page, expect, test } from "@playwright/test";

import { withAdminAccessKey } from "../access_key_admin_assignment";
import { dismissOnboarding, registerUser, unique } from "../helpers";

import { createLockedCategory, fillRemainingFields } from "./exam_helpers";

const VIEWPORTS = [
  { name: "laptop", width: 1440, height: 900, mobile: false },
  { name: "tablet", width: 1024, height: 768, mobile: true },
  { name: "phone", width: 375, height: 812, mobile: true },
];

const SUBJECTS = [
  { id: "anatomie", name: "Anatomie" },
  { id: "biochemie", name: "Biochemie" },
  { id: "physiologie", name: "Physiologie" },
  { id: "zahnersatzkunde", name: "Zahnersatzkunde" },
];

async function expectNotClipped(locator: Locator) {
  const overflow = await locator.evaluate((el) => ({
    scroll: el.scrollWidth,
    client: el.clientWidth,
  }));
  expect(overflow.scroll).toBeLessThanOrEqual(overflow.client);
}

async function expectInside(inner: Locator, outer: Locator) {
  const a = await inner.boundingBox();
  const b = await outer.boundingBox();
  expect(a && b).toBeTruthy();
  expect(a!.x).toBeGreaterThanOrEqual(b!.x);
  expect(a!.x + a!.width).toBeLessThanOrEqual(b!.x + b!.width + 0.5);
}

async function noHorizontalScroll(page: Page) {
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBe(true);
}

async function shot(page: Page, name: string) {
  const dir = process.env["EXAM_LAYOUT_SHOTS"];
  if (dir) await page.screenshot({ path: `${dir}/${name}.png` });
}

for (const vp of VIEWPORTS) {
  test.describe(`exam protocol layout on ${vp.name}`, () => {
    test.use({
      viewport: { width: vp.width, height: vp.height },
      hasTouch: vp.mobile,
      isMobile: vp.mobile,
    });

    test(`buttons fit on ${vp.name}`, async ({ page }) => {
      test.setTimeout(120_000);
      const seed = unique("gpl");
      const memberHandle = unique("pruefling");

      await registerUser(page, memberHandle);
      await dismissOnboarding(page);
      await page.evaluate(() =>
        localStorage.setItem("storyden-language", "de"),
      );

      const category = await createLockedCategory(seed, memberHandle);
      const title = `Fragensammlung zum Physikum ${seed}`;
      const survey = await withAdminAccessKey(({ examSurveyCreate }) =>
        examSurveyCreate({
          title,
          category_id: category.id,
          subjects: SUBJECTS,
        }),
      );

      await page.goto(`/d/${category.slug}`);
      const card = page
        .getByTestId("exam-survey-thread-card")
        .filter({ hasText: title });
      await expect(card).toBeVisible({ timeout: 15000 });
      const cta = card.getByRole("link", { name: "Jetzt starten" });
      await cta.scrollIntoViewIfNeeded();
      await expect(cta).toBeVisible();
      await expectNotClipped(cta);
      await expectInside(cta, card);
      await noHorizontalScroll(page);
      await card.scrollIntoViewIfNeeded();
      await shot(page, `${vp.name}-1-thread-card`);

      await page.goto(`/gedankenprotokolle/${survey.id}?tab=mine`);
      for (const subject of SUBJECTS) {
        const row = page.locator(`[data-subject="${subject.id}"]`);
        const write = row.getByRole("link", { name: "Schreiben" });
        await expect(write).toBeVisible({ timeout: 15000 });
        await expectNotClipped(write);
        await expectInside(write, row);
      }
      await noHorizontalScroll(page);
      await page.locator('[data-subject="anatomie"]').scrollIntoViewIfNeeded();
      await shot(page, `${vp.name}-2-my-protocols`);

      await page.goto(`/gedankenprotokolle/${survey.id}/anatomie`);
      const bar = page.getByTestId("exam-submit-bar");
      const submit = bar.getByRole("button", { name: "Abgeben" });
      await expect(submit).toBeInViewport({ timeout: 15000 });
      await expectNotClipped(submit);
      await expectInside(submit, bar);
      await noHorizontalScroll(page);

      const s = await submit.boundingBox();
      const b = await bar.boundingBox();
      expect(b!.x + b!.width - (s!.x + s!.width)).toBeLessThan(40);

      await page
        .locator('[data-field="questions"] textarea')
        .fill("1) Schultergelenk");
      await shot(page, `${vp.name}-3-editor`);

      await fillRemainingFields(page);
      await page.locator('[data-field="examiner"] input').fill("Dr. Layout");
      await submit.click();
      await expect(
        page.locator('[data-status="submitted"]').first(),
      ).toBeVisible({
        timeout: 15000,
      });

      await page.goto(`/d/${category.slug}`);
      const segment = card
        .locator('[data-subject-status="submitted"] > div')
        .first();
      await expect(segment).toBeVisible({ timeout: 15000 });
      const colour = await segment.evaluate(
        (el) => getComputedStyle(el).backgroundColor,
      );
      expect(colour).not.toBe("rgba(0, 0, 0, 0)");
      await card.scrollIntoViewIfNeeded();
      await shot(page, `${vp.name}-4-progress`);
    });
  });
}
