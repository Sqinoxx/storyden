import { Browser, Page, expect, test } from "@playwright/test";

import { withAdminAccessKey } from "../access_key_admin_assignment";
import { registerUser, unique } from "../helpers";

const PHONE = { width: 390, height: 844 };
const DESKTOP = { width: 1280, height: 800 };
const SPOTLIGHT_KEY = "storyden:feature-spotlight:marketplace-2026-12";
const SCREENSHOT_DIR = process.env["SPOTLIGHT_SCREENSHOT_DIR"];

async function enableMarketplace() {
  await withAdminAccessKey(async ({ adminSettingsUpdate }) => {
    await adminSettingsUpdate({ services: { market: { enabled: true } } });
  });
}

async function signedInState(browser: Browser) {
  const context = await browser.newContext();
  const page = await context.newPage();
  await registerUser(page, unique("spotlight"));
  const state = await context.storageState();
  await context.close();
  return state;
}

async function openHome(
  browser: Browser,
  viewport: typeof PHONE,
  options: { locale?: string; seen?: boolean; animate?: boolean } = {},
) {
  const context = await browser.newContext({
    storageState: await signedInState(browser),
    viewport,
    locale: options.locale ?? "en-US",
    deviceScaleFactor: 2,
    reducedMotion: options.animate ? "no-preference" : "reduce",
  });
  await context.addInitScript(
    ({ key, seen }) => {
      window.localStorage.setItem("onboarding-status", "complete");
      if (seen && !window.localStorage.getItem(key)) {
        window.localStorage.setItem(key, "seen");
      }
    },
    { key: SPOTLIGHT_KEY, seen: !!options.seen },
  );
  const page = await context.newPage();
  await page.goto("/");
  await page.waitForLoadState("networkidle");
  const hideMessage = page.getByRole("button", { name: "Hide this message" });
  if (await hideMessage.isVisible().catch(() => false)) {
    await hideMessage.click();
  }
  const openSidebar = page.getByRole("button", {
    name: /Open navigation sidebar|Navigationsleiste öffnen/,
  });
  if (
    viewport.width >= DESKTOP.width &&
    (await openSidebar.isVisible().catch(() => false))
  ) {
    await openSidebar.click();
  }
  return page;
}

function spotlight(page: Page) {
  return page.getByTestId("feature-spotlight");
}

test.describe("Feature spotlight", () => {
  test.describe.configure({ mode: "serial" });

  test.beforeAll(enableMarketplace);

  test("points at the flea market on a phone until dismissed", async ({
    browser,
  }) => {
    const page = await openHome(browser, PHONE);

    await expect(spotlight(page)).toBeVisible({ timeout: 10000 });
    await expect(spotlight(page)).toContainText("Now new: Flea market");

    const bubble = await spotlight(page).boundingBox();
    const target = await page
      .locator('a[href="/flohmarkt"]')
      .last()
      .boundingBox();
    expect(bubble && target && bubble.y + bubble.height).toBeLessThan(
      target!.y,
    );

    await spotlight(page).getByRole("button", { name: "Got it" }).click();
    await expect(spotlight(page)).toBeHidden();

    await page.reload();
    await page.waitForLoadState("networkidle");
    await page.waitForTimeout(1500);
    await expect(spotlight(page)).toBeHidden();

    await page.context().close();
  });

  test("points at the sidebar entry on desktop and clicking it dismisses", async ({
    browser,
  }) => {
    const page = await openHome(browser, DESKTOP);

    await expect(spotlight(page)).toBeVisible({ timeout: 10000 });

    await page.getByRole("link", { name: "Flea market" }).first().click();
    await expect(page).toHaveURL(/\/flohmarkt/);
    await expect(spotlight(page)).toBeHidden();

    await page.goto("/");
    await page.waitForTimeout(1500);
    await expect(spotlight(page)).toBeHidden();

    await page.context().close();
  });

  test("stays out of the way while a menu is open", async ({ browser }) => {
    const page = await openHome(browser, PHONE);
    const menu = page.getByRole("menu");

    await page.getByRole("button", { name: "Account menu" }).click();
    await expect(menu).toBeVisible();
    await expect(spotlight(page)).toBeHidden();
    await page.waitForTimeout(1500);
    await expect(menu).toBeVisible();
    await expect(spotlight(page)).toBeHidden();

    await page.keyboard.press("Escape");
    await expect(menu).toBeHidden();
    await expect(spotlight(page)).toBeVisible({ timeout: 10000 });

    await page.getByRole("button", { name: "Account menu" }).click();
    await expect(spotlight(page)).toBeHidden();
    await expect(menu).toBeVisible();

    await page.context().close();
  });

  test("screenshots", async ({ browser }) => {
    test.skip(!SCREENSHOT_DIR, "SPOTLIGHT_SCREENSHOT_DIR not set");

    for (const [name, viewport] of [
      ["phone", PHONE],
      ["desktop", DESKTOP],
    ] as const) {
      for (const seen of [true, false]) {
        const page = await openHome(browser, viewport, {
          locale: "de-DE",
          seen,
          animate: true,
        });
        if (!seen) {
          await expect(spotlight(page)).toBeVisible({ timeout: 10000 });
        }
        await page.waitForTimeout(1500);
        await page.screenshot({
          path: `${SCREENSHOT_DIR}/${name}-${seen ? "before" : "after"}.png`,
        });
        await page.context().close();
      }
    }
  });
});
