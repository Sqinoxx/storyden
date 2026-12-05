import { Page, expect } from "@playwright/test";

import { withAdminAccessKey } from "../access_key_admin_assignment";

export const MULTI_FIELDS = [
  "question_sharing",
  "examiner_style",
  "question_difficulty",
  "grading",
  "atmosphere",
];

export async function createLockedCategory(seed: string, memberHandle: string) {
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

export async function fillRemainingFields(page: Page) {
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
  await gradeButton(page, 2).click();
  await page
    .locator('[data-field="questions"] textarea')
    .fill("1) Schultergelenk\n2) Plexus brachialis");
}

export function gradeButton(page: Page, grade: number) {
  return page
    .locator('[data-field="grade"]')
    .getByRole("button", { name: new RegExp(`^${grade} `) });
}

export function saveIndicator(page: Page) {
  return page.getByTestId("exam-save-indicator").first();
}

export async function enterFirstName(page: Page, name: string) {
  const form = page.getByTestId("exam-first-name");
  await expect(form).toContainText("deleted automatically");
  await form.locator('input[name="first_name"]').fill(name);
  await form.getByRole("button", { name: "Save" }).click();
  await expect(form).toBeHidden({ timeout: 15000 });
}
