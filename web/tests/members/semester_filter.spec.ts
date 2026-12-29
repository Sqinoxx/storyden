import { Page, expect, test } from "@playwright/test";

import { clearOverlays, registerUser, unique } from "../helpers";

function row(page: Page, handle: string) {
  return page.getByRole("row").filter({ hasText: handle });
}

function bar(page: Page, semester: number) {
  return page.getByRole("button", {
    name: new RegExp(`^${semester}\\. Fachsemester: \\d+$`),
  });
}

test("members can be filtered by semester", async ({ browser }) => {
  const seventh = unique("sem7");
  const ninth = unique("sem9");

  const other = await browser.newContext();
  await registerUser(await other.newPage(), seventh, 7);
  await other.close();

  const context = await browser.newContext();
  const page = await context.newPage();
  await registerUser(page, ninth, 9);

  await page.goto("/m");
  await clearOverlays(page);
  await expect(row(page, seventh)).toBeVisible();
  await expect(row(page, ninth)).toBeVisible();

  await test.step("clicking a semester bar filters the list", async () => {
    await bar(page, 7).click();
    await expect(page).toHaveURL(/semester=7/);
    await expect(bar(page, 7)).toHaveAttribute("aria-pressed", "true");
    await expect(row(page, seventh)).toBeVisible();
    await expect(row(page, ninth)).toHaveCount(0);
  });

  await test.step("the filter menu switches semester", async () => {
    await page.getByRole("button", { name: "Filter by semester" }).click();
    await page.getByRole("menuitem", { name: "9. Fachsemester" }).click();
    await expect(page).toHaveURL(/semester=9/);
    await expect(bar(page, 9)).toHaveAttribute("aria-pressed", "true");
    await expect(row(page, ninth)).toBeVisible();
    await expect(row(page, seventh)).toHaveCount(0);
  });

  await test.step("the filter survives a reload", async () => {
    await page.reload();
    await expect(bar(page, 9)).toHaveAttribute("aria-pressed", "true");
    await expect(row(page, ninth)).toBeVisible();
    await expect(row(page, seventh)).toHaveCount(0);
  });

  await test.step("clicking the active bar clears the filter", async () => {
    await bar(page, 9).click();
    await expect(page).not.toHaveURL(/semester=/);
    await expect(row(page, seventh)).toBeVisible();
    await expect(row(page, ninth)).toBeVisible();
  });

  await context.close();
});
