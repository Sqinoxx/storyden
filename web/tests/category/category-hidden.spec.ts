import { Page, expect, test } from "@playwright/test";

import {
  createAdmin,
  login,
  withAdminAccessKey,
} from "../access_key_admin_assignment";
import {
  PASSWORD,
  dismissOnboarding,
  openSidebar,
  registerUser,
  unique,
} from "../helpers";

function sidebarRow(page: Page, name: string) {
  return page.locator('[data-part="branch-control"]').filter({ hasText: name });
}

async function chooseMenuItem(page: Page, category: string, item: string) {
  const row = sidebarRow(page, category);
  await row.hover();
  await row.getByRole("button", { name: "More options" }).click();
  await page.getByRole("menuitem", { name: item }).click();
}

test("admin hides a category for everyone else and shows it again", async ({
  page,
  browser,
}) => {
  const seed = unique("hidden");
  const name = `Books ${seed}`;
  const slug = `books-${seed}`;

  await withAdminAccessKey(async ({ categoryCreate }) => {
    await categoryCreate({
      colour: "#3b82f6",
      description: `Hidden ${seed}`,
      name,
      slug,
    });
  });

  const admin = unique("hideadmin").replace(/-/g, "");
  await createAdmin(page.context(), admin, PASSWORD);
  await login(page, admin, PASSWORD);
  await page.goto("/d");
  await dismissOnboarding(page);
  await openSidebar(page);

  const memberContext = await browser.newContext();
  const member = await memberContext.newPage();
  await registerUser(member, unique("hidemember"));
  await member.goto("/d");
  await openSidebar(member);
  await expect(member.getByText(name).first()).toBeVisible();

  await chooseMenuItem(page, name, "Hide for everyone");
  await expect(
    sidebarRow(page, name).getByTestId("category-hidden-icon"),
  ).toBeVisible({ timeout: 10000 });

  await member.goto("/d");
  await expect(member.locator("main").first()).toBeVisible();
  await expect(member.getByText(name)).toHaveCount(0);
  await member.goto(`/d/${slug}`);
  await expect(member.getByText(name)).toHaveCount(0);

  await page.goto(`/d/${slug}`);
  await expect(
    page.getByTestId("category-hidden-banner").filter({ visible: true }),
  ).toHaveCount(1);

  await page.goto("/d");
  await openSidebar(page);
  await chooseMenuItem(page, name, "Show for everyone");
  await expect(
    sidebarRow(page, name).getByTestId("category-hidden-icon"),
  ).toHaveCount(0, { timeout: 10000 });

  await member.goto("/d");
  await openSidebar(member);
  await expect(member.getByText(name).first()).toBeVisible();

  await memberContext.close();
});
