import { Page, expect, test } from "@playwright/test";

import {
  createAdmin,
  login,
  withAdminAccessKey,
} from "../access_key_admin_assignment";
import { PASSWORD, clearOverlays, registerUser, unique } from "../helpers";

// Headless Chromium reports notifications as denied, so pretend the member has
// not been asked yet. Subscribing is never reached in these tests.
async function stubUndecidedPermission(page: Page) {
  await page.addInitScript(() => {
    Object.defineProperty(Notification, "permission", {
      configurable: true,
      get: () => "default",
    });
  });
}

async function openNotificationSettings(page: Page) {
  await page.goto("/settings?tab=notifications");
  await clearOverlays(page);
  await expect(page.getByTestId("push-preference-groups")).toBeVisible({
    timeout: 10000,
  });
}

async function expandGroup(page: Page, id: string) {
  const group = page.getByTestId(`push-group-${id}`);
  await group.locator("summary").click();
  await expect(group).toHaveAttribute("open", "");
  return group;
}

test.describe("Push notification preferences", () => {
  test("members only see groups they may receive and changes persist", async ({
    page,
  }) => {
    await registerUser(page, unique("pushmember"));
    await openNotificationSettings(page);

    await expect(page.getByTestId("push-group-marketplace")).toBeVisible();
    await expect(page.getByTestId("push-group-access")).toBeVisible();
    await expect(page.getByTestId("push-group-access_manage")).toHaveCount(0);
    await expect(page.getByTestId("push-group-moderation")).toHaveCount(0);
    await expect(page.getByTestId("push-group-admin")).toHaveCount(0);

    const market = await expandGroup(page, "marketplace");
    await expect(
      market.getByTestId("push-pref-listing_expiring"),
    ).toHaveAttribute("data-state", "unchecked");
    const offer = market.getByTestId("push-pref-listing_offer_received");
    await expect(offer).toHaveAttribute("data-state", "checked");

    const saved = page.waitForResponse(
      (r) =>
        r.url().includes("/notifications/preferences") &&
        r.request().method() === "PATCH" &&
        r.ok(),
    );
    await offer.click();
    await saved;
    await expect(offer).toHaveAttribute("data-state", "unchecked");

    await openNotificationSettings(page);
    const reloaded = await expandGroup(page, "marketplace");
    await expect(
      reloaded.getByTestId("push-pref-listing_offer_received"),
    ).toHaveAttribute("data-state", "unchecked");
    await expect(
      reloaded.getByTestId("push-pref-listing_expiring"),
    ).toHaveAttribute("data-state", "unchecked");
  });

  test("admins also see staff groups and access requests start disabled", async ({
    page,
  }) => {
    const handle = unique("pushadmin");
    await createAdmin(page.context(), handle, PASSWORD);
    await login(page, handle, PASSWORD);
    await openNotificationSettings(page);

    await expect(page.getByTestId("push-group-moderation")).toBeVisible();
    await expect(page.getByTestId("push-group-admin")).toBeVisible();

    const manage = await expandGroup(page, "access_manage");
    await expect(
      manage.getByTestId("push-pref-access_requested"),
    ).toHaveAttribute("data-state", "unchecked");

    const account = await expandGroup(page, "account");
    await expect(
      account.getByTestId("push-pref-warning_issued"),
    ).toHaveAttribute("data-disabled", "");
  });

  test("requesting access offers push once", async ({ page }) => {
    const seed = unique("pushpass");
    const pass = await withAdminAccessKey(({ accessPassCreate }) =>
      accessPassCreate({ name: `Skripten ${seed}` }),
    );

    await stubUndecidedPermission(page);
    await registerUser(page, unique("pushstudent"));

    await page.goto("/access");
    await clearOverlays(page);
    const card = page.getByRole("region", { name: pass.name });
    await card.getByRole("button", { name: "Request access" }).click();

    const prompt = page.getByTestId("push-prompt");
    await expect(prompt).toBeVisible({ timeout: 10000 });
    await expect(prompt.getByTestId("push-help")).toHaveCount(0);
    await prompt.getByTestId("push-help-toggle").click();
    const help = prompt.getByTestId("push-help");
    await expect(help).toBeVisible();
    await expect(
      help.getByRole("button", { name: "Computer", pressed: true }),
    ).toBeVisible();
    const androidBox = await help
      .getByRole("button", { name: "Android" })
      .boundingBox();
    expect(androidBox?.width ?? 0).toBeGreaterThan(60);
    await help.getByRole("button", { name: "iPhone/iPad" }).click();
    await expect(help.getByText("Add to Home Screen")).toBeVisible();
    await prompt.getByRole("button", { name: "Later" }).click();
    await expect(prompt).toHaveCount(0);

    await card.getByRole("button", { name: /withdraw/i }).click();
    await card.getByRole("button", { name: "Request access" }).click();
    await expect(card.getByRole("button", { name: /withdraw/i })).toBeVisible({
      timeout: 10000,
    });
    await expect(page.getByTestId("push-prompt")).toHaveCount(0);
  });
});
