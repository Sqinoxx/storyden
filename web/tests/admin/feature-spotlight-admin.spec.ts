import { Browser, BrowserContext, Page, expect, test } from "@playwright/test";

import {
  createAdmin,
  withAdminAccessKey,
} from "../access_key_admin_assignment";
import { DefaultFrontendConfig } from "../../src/lib/settings/settings";
import { PASSWORD, login, registerUser, unique } from "../helpers";

const PHONE = { width: 390, height: 844 };
const DESKTOP = { width: 1280, height: 900 };
const SCREENSHOT_DIR = process.env["SPOTLIGHT_SCREENSHOT_DIR"];

async function resetSpotlights() {
  await withAdminAccessKey(async ({ adminSettingsUpdate }) => {
    const current = await adminSettingsUpdate({});
    const updated = await adminSettingsUpdate({
      services: { market: { enabled: true } },
      metadata: {
        ...DefaultFrontendConfig,
        ...(current.metadata ?? {}),
        spotlights: {
          marketplace: {
            enabled: true,
            title: "",
            description: "",
            version: 1,
          },
        },
      },
    });
    expect(updated.metadata?.["spotlights"]).toEqual({
      marketplace: { enabled: true, title: "", description: "", version: 1 },
    });
  });
}

async function skipOnboarding(context: BrowserContext) {
  await context.addInitScript(() => {
    window.localStorage.setItem("onboarding-status", "complete");
  });
}

async function adminPage(browser: Browser) {
  const context = await browser.newContext({ viewport: DESKTOP });
  await skipOnboarding(context);
  const page = await context.newPage();
  const username = unique("spotadmin");
  await createAdmin(context, username, PASSWORD);
  await login(page, username);
  await page.goto("/admin?tab=spotlights");
  await page.waitForLoadState("networkidle");
  return page;
}

async function memberPage(browser: Browser, locale = "en-US") {
  const signup = await browser.newContext();
  const signupPage = await signup.newPage();
  await registerUser(signupPage, unique("spotmember"));
  const storageState = await signup.storageState();
  await signup.close();

  const context = await browser.newContext({
    storageState,
    viewport: PHONE,
    locale,
    deviceScaleFactor: 2,
    reducedMotion: "reduce",
  });
  await skipOnboarding(context);
  const page = await context.newPage();
  await page.goto("/");
  await page.waitForLoadState("networkidle");
  return page;
}

function card(page: Page) {
  return page.getByTestId("spotlight-admin-marketplace");
}

function spotlight(page: Page) {
  return page.getByTestId("feature-spotlight");
}

async function save(page: Page) {
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Settings saved")).toBeVisible({
    timeout: 10000,
  });
}

test.describe("Feature spotlight admin", () => {
  test.describe.configure({ mode: "serial" });

  test.beforeEach(resetSpotlights);
  test.afterAll(resetSpotlights);

  test("custom text reaches members", async ({ browser }) => {
    const admin = await adminPage(browser);
    await card(admin).getByLabel("Title").fill("Flohmarkt ist offen!");
    await card(admin)
      .getByLabel("Text")
      .fill("Schau vorbei und finde Schnäppchen.");
    await expect(card(admin).getByTestId("spotlight-preview")).toContainText(
      "Flohmarkt ist offen!",
    );
    await save(admin);

    const member = await memberPage(browser);
    await expect(spotlight(member)).toContainText("Flohmarkt ist offen!", {
      timeout: 10000,
    });
    await expect(spotlight(member)).toContainText(
      "Schau vorbei und finde Schnäppchen.",
    );
  });

  test("switched off hides the hint", async ({ browser }) => {
    const admin = await adminPage(browser);
    await card(admin).getByText("Show hint").click();
    await save(admin);

    const member = await memberPage(browser);
    await member.waitForTimeout(2000);
    await expect(spotlight(member)).toBeHidden();
  });

  test("show again brings back a dismissed hint", async ({ browser }) => {
    const member = await memberPage(browser);
    await expect(spotlight(member)).toBeVisible({ timeout: 10000 });
    await spotlight(member).getByRole("button", { name: "Got it" }).click();
    await expect(spotlight(member)).toBeHidden();

    const admin = await adminPage(browser);
    const showAgain = card(admin).getByRole("button", {
      name: "Show to everyone again",
    });
    await showAgain.click();
    await save(admin);

    await member.reload();
    await expect(spotlight(member)).toBeVisible({ timeout: 10000 });
  });

  test("screenshots", async ({ browser }) => {
    test.skip(!SCREENSHOT_DIR, "SPOTLIGHT_SCREENSHOT_DIR not set");

    const signup = await browser.newContext({ viewport: DESKTOP });
    const signupPage = await signup.newPage();
    const username = unique("spotadmin");
    await createAdmin(signup, username, PASSWORD);
    await login(signupPage, username);
    const storageState = await signup.storageState();
    await signup.close();

    const context = await browser.newContext({
      storageState,
      viewport: DESKTOP,
      locale: "de-DE",
      deviceScaleFactor: 2,
    });
    await skipOnboarding(context);
    const page = await context.newPage();
    await page.goto("/admin?tab=spotlights");
    await page.waitForLoadState("networkidle");
    await page.waitForTimeout(1500);
    await page.screenshot({ path: `${SCREENSHOT_DIR}/admin.png` });
    await context.close();
  });
});
