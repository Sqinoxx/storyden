import { expect, test } from "@playwright/test";

import {
  createAdmin,
  login,
  withAdminAccessKey,
} from "../access_key_admin_assignment";

const PASSWORD = "TestPassword123!";

test("statistics center filters, selects measures and fits on a phone", async ({
  page,
}, testInfo) => {
  const seed = Date.now().toString(36);
  const handle = `center-admin-${seed}`;

  await withAdminAccessKey(async ({ threadCreate }) => {
    await threadCreate({
      title: `Center thread ${seed}`,
      body: `Center body ${seed}`,
      visibility: "published",
    });
  });
  await createAdmin(page.context(), handle, PASSWORD);
  await login(page, handle, PASSWORD);

  await page.goto("/admin?tab=statistics");
  await page.getByRole("link", { name: "Große Statistik öffnen" }).click();
  await expect(page).toHaveURL(/\/admin\/statistik/);
  await expect(
    page.getByRole("heading", { name: "Statistik", exact: true }),
  ).toBeVisible();

  const recorder = page.getByRole("region", { name: "Verlauf" });
  await recorder.getByRole("button", { name: /^Besuche/ }).click();
  await expect(
    recorder.getByRole("heading", { name: "Besuche" }),
  ).toBeVisible();
  await expect(page).toHaveURL(/wert=visit/);

  await page.getByRole("button", { name: /Letzte 30 Tage/ }).click();
  await page.getByRole("button", { name: "Letzte 7 Tage" }).click();
  await expect(page).toHaveURL(/zeitraum=7/);

  await page.getByRole("button", { name: "Einen Zeitraum zurück" }).click();
  await expect(page).toHaveURL(/von=\d{4}-\d{2}-\d{2}/);
  await expect(page.getByText("Eigener Zeitraum")).toBeVisible();

  await page.getByLabel("Wer").selectOption("semester:5");
  await expect(
    page.getByText("Die folgenden Aufschlüsselungen gelten immer für alle."),
  ).toBeVisible();

  await page.screenshot({
    path: testInfo.outputPath("center-desktop.png"),
    fullPage: true,
  });

  await page.setViewportSize({ width: 390, height: 844 });
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth,
  );
  expect(overflow).toBe(false);
});
