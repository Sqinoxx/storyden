import { Page, expect, test } from "@playwright/test";

import {
  createAdmin,
  login,
  withAdminAccessKey,
} from "../access_key_admin_assignment";
import {
  PASSWORD,
  clearOverlays,
  menuSettled,
  pickCategoryInDialog,
  unique,
} from "../helpers";

async function seed() {
  const id = unique("threadmove");
  const names = {
    source: `Source ${id}`,
    parent: `Parent ${id}`,
    child: `Child ${id}`,
    thread: `Movable ${id}`,
  };

  await withAdminAccessKey(async ({ categoryCreate, threadCreate }) => {
    const source = await categoryCreate({
      colour: "#3b82f6",
      description: names.source,
      name: names.source,
      slug: `source-${id}`,
    });
    const parent = await categoryCreate({
      colour: "#3b82f6",
      description: names.parent,
      name: names.parent,
      slug: `parent-${id}`,
    });
    await categoryCreate({
      colour: "#3b82f6",
      description: names.child,
      name: names.child,
      slug: `child-${id}`,
      parent: parent.id,
    });
    await threadCreate({
      title: names.thread,
      body: "<body><p>move me</p></body>",
      category: source.id,
      visibility: "published",
    });
  });

  return { id, names };
}

async function openThreadCardMenu(page: Page, title: string) {
  const card = page
    .getByRole("article")
    .filter({ has: page.getByRole("heading", { name: title }) });
  await card.getByRole("button", { name: "More options" }).click();
  await menuSettled(page);
}

async function loginAsAdmin(page: Page) {
  const admin = unique("tmadmin").replace(/-/g, "");
  await createAdmin(page.context(), admin, PASSWORD);
  await login(page, admin, PASSWORD);
}

for (const viewport of [
  { width: 1280, height: 720 },
  { width: 375, height: 812 },
]) {
  test(`moves a thread from the overview at ${viewport.width}px`, async ({
    page,
  }) => {
    const { id, names } = await seed();
    await loginAsAdmin(page);
    await page.setViewportSize(viewport);
    await page.goto(`/d/source-${id}`);
    await clearOverlays(page);

    await openThreadCardMenu(page, names.thread);
    await page.getByRole("menuitem", { name: "Move", exact: true }).click();

    const panel = page.getByRole("dialog").getByTestId("category-tree-panel");
    await expect(panel).toBeVisible();

    await panel.hover();
    await page.mouse.move(5, 5, { steps: 5 });
    await page.waitForTimeout(600);
    await expect(panel).toBeVisible();

    await pickCategoryInDialog(page, names.parent, names.child);

    await expect(page.getByRole("heading", { name: names.thread })).toHaveCount(
      0,
      { timeout: 10000 },
    );

    await page.goto(`/d/child-${id}`);
    await expect(
      page.getByRole("heading", { name: names.thread }),
    ).toBeVisible();
  });
}

test("a submenu opens above the menu it overlaps", async ({ page }) => {
  const { id, names } = await seed();
  await loginAsAdmin(page);
  await page.setViewportSize({ width: 375, height: 812 });
  await page.goto(`/d/source-${id}`);
  await clearOverlays(page);

  await openThreadCardMenu(page, names.thread);
  await page.getByRole("menuitem", { name: "Change semester" }).click();
  await expect(page.getByRole("menu")).toHaveCount(2);
  await menuSettled(page);

  const result = await page.getByRole("menu").evaluateAll((menus) => {
    const submenu = menus.find((m) => m.hasAttribute("data-nested"));
    const parent = menus.find((m) => m !== submenu);
    if (!submenu || !parent) throw new Error("expected a menu and a submenu");

    const inner = submenu.getBoundingClientRect();
    const outer = parent.getBoundingClientRect();
    const overlaps =
      inner.left < outer.right &&
      inner.right > outer.left &&
      inner.top < outer.bottom &&
      inner.bottom > outer.top;

    const covered = Array.from(submenu.querySelectorAll('[role="menuitem"]'))
      .map((item) => ({ item, rect: item.getBoundingClientRect() }))
      .filter(({ rect }) => rect.top >= inner.top && rect.bottom <= inner.bottom)
      .filter(({ rect }) =>
        [0.1, 0.5, 0.9].some((x) => {
          const hit = document.elementFromPoint(
            rect.left + rect.width * x,
            rect.top + rect.height / 2,
          );
          return hit?.closest('[role="menu"]') !== submenu;
        }),
      )
      .map(({ item }) => item.textContent);

    return { overlaps, covered };
  });
  expect(result).toEqual({ overlaps: true, covered: [] });
});
