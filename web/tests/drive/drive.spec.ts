import { expect, test } from "@playwright/test";

import { createAdmin, login } from "../access_key_admin_assignment";
import { dismissOnboarding, unique } from "../helpers";

import {
  MOCK_ROOT_FOLDER_ID,
  MOCK_SUB_FOLDER_ID,
  addFolder,
  stubFolderEntries,
} from "./drive_helpers";

const PASSWORD = "TestPassword123!";

test.describe("google drive browser", () => {
  test("admin registers a folder and members can browse into it", async ({
    page,
  }) => {
    const suffix = unique("drive");
    const admin = `admin${suffix}`;
    const folderName = `Course material ${suffix}`;

    await createAdmin(page.context(), admin, PASSWORD);
    await login(page, admin, PASSWORD);
    await dismissOnboarding(page);

    await addFolder(page, folderName, MOCK_ROOT_FOLDER_ID);

    await page.goto("/drive");
    const folderLink = page.getByRole("link", { name: folderName });
    await expect(folderLink).toBeVisible();

    await folderLink.click();
    await page.waitForURL(/\/drive\/[^/]+$/);

    await expect(
      page.getByRole("cell", { name: "notes.txt", exact: true }),
    ).toBeVisible();

    // Descending keeps a trail back to the registered folder, which carries
    // the administrator's name rather than the folder's name inside Drive.
    const subfolder = page.getByRole("link", { name: "Handouts" });
    await expect(subfolder).toBeVisible();
    await subfolder.click();

    await expect(
      page.getByRole("cell", { name: "handout.pdf", exact: true }),
    ).toBeVisible();
    await expect(page.getByRole("link", { name: folderName })).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Handouts", level: 1 }),
    ).toBeVisible();

    await page.getByRole("button", { name: "Up one level" }).click();
    await expect(
      page.getByRole("heading", { name: folderName, level: 1 }),
    ).toBeVisible();
    await page.getByRole("button", { name: "Up one level" }).click();
    await page.waitForURL(/\/drive$/);
    await expect(page.getByRole("link", { name: folderName })).toBeVisible();
  });

  test("a full folder can be searched, sorted and paged through in the preview", async ({
    page,
  }) => {
    const suffix = unique("drivefull");
    const admin = `admin${suffix}`;
    const folderName = `Lectures ${suffix}`;

    await createAdmin(page.context(), admin, PASSWORD);
    await login(page, admin, PASSWORD);
    await dismissOnboarding(page);
    await addFolder(page, folderName, MOCK_ROOT_FOLDER_ID);

    await stubFolderEntries(page, [
      ...Array.from({ length: 10 }, (_, i) => ({
        name: `Lecture ${i + 1}.txt`,
        mime_type: "text/plain",
        size: (i + 1) * 1000,
      })),
      { name: "Old exams", mime_type: "folder", is_folder: true },
    ]);

    await page.goto("/drive");
    await page.getByRole("link", { name: folderName }).click();

    const files = page.getByRole("button", { name: /^Lecture \d+\.txt$/ });
    await expect(files).toHaveCount(10);
    await expect(files.nth(1)).toHaveText("Lecture 2.txt");
    await expect(files.nth(9)).toHaveText("Lecture 10.txt");

    await page.getByRole("button", { name: "Size", exact: true }).click();
    await expect(files.first()).toHaveText("Lecture 10.txt");
    await page.getByRole("button", { name: "Name", exact: true }).click();
    await expect(files.first()).toHaveText("Lecture 1.txt");

    const search = page.getByRole("textbox", { name: "Search this folder" });
    await search.fill("lecture 1");
    await expect(files).toHaveText(["Lecture 1.txt", "Lecture 10.txt"]);
    await expect(page.getByRole("link", { name: "Old exams" })).toBeHidden();

    await files.first().click();
    const previous = page.getByRole("button", { name: "Previous file" });
    const next = page.getByRole("button", { name: "Next file" });
    await expect(previous).toBeDisabled();
    await next.click();
    await expect(next).toBeDisabled();
    await page.keyboard.press("ArrowLeft");
    await expect(previous).toBeDisabled();
    await page.keyboard.press("Escape");
    await expect(next).toBeHidden();

    await search.fill("nothing like this");
    await expect(page.getByText("Nothing in this folder matches")).toBeVisible();
    await page.getByRole("button", { name: "Clear search" }).last().click();
    await expect(files).toHaveCount(10);
  });

  test("restricted folders are not offered to signed-out visitors", async ({
    page,
    browser,
  }) => {
    const suffix = unique("drivehidden");
    const admin = `admin${suffix}`;
    const folderName = `Staff shelf ${suffix}`;

    await createAdmin(page.context(), admin, PASSWORD);
    await login(page, admin, PASSWORD);
    await dismissOnboarding(page);

    await addFolder(page, folderName, MOCK_SUB_FOLDER_ID);

    const row = page.getByRole("row", { name: new RegExp(folderName) });
    await row
      .getByRole("combobox", { name: `Visibility for ${folderName}` })
      .click();
    await page.getByRole("option", { name: "Admins only" }).click();
    await expect(row.getByText("Admins only")).toBeVisible();

    const visitorContext = await browser.newContext();

    try {
      const visitorPage = await visitorContext.newPage();
      await visitorPage.goto("/drive");

      await expect(
        visitorPage.getByRole("link", { name: folderName }),
      ).toBeHidden();
    } finally {
      await visitorContext.close();
    }
  });
});
